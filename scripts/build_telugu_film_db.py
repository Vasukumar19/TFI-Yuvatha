"""Build relational Telugu cinema CSV tables from English Wikipedia + Wikidata.

Outputs (under --out-dir, default: telugu_film_db/):
  - actors.csv        : Profile & summary counts for the 34 listed actors
  - films.csv         : Deduplicated film metadata (release date w/ precision, crew, genres, runtime, budget, box office, IMDb, wiki links)
  - cast.csv          : Acting/voice credits linking films & actors (with character & role qualifiers)
  - crew_credits.csv  : Non-acting film credits (director, producer, writer, singer/performer, composer, narrator, lyricist, choreographer)
  - other_works.csv   : Non-film acting/voice credits (TV/web series, specials, etc.)
  - awards.csv        : Actor awards & nominations (both film-linked and career/non-film awards)
  - film_awards.csv   : Awards & nominations attached directly to the films

Notes on fixes vs. the original snippet:
  - Completed the truncated main() loop, deduplication, and CSV writers.
  - Eliminated SPARQL Cartesian product explosion by splitting film list discovery
    from batched film-metadata queries (chunked VALUES ?film, one VALUES ?prop query).
  - Properly reads wikibase:timePrecision on P577/P569 so year-only dates (prec=9)
    no longer emit fake "-01-01" release dates or misclassify upcoming films,
    and prefers higher-precision dates over MIN() picking a coarse YYYY-01-01 row.
  - Marks missing release dates as "unknown" instead of blindly "upcoming".
  - Filters out wikibase:DeprecatedRank statements on cast/crew/dates/awards.
  - Makes pq:P1686 ("for work") OPTIONAL in actor awards so career awards and
    film-less awards (e.g., Padma awards, Chiranjeevi's Wikidata awards) are kept;
    also checks pq:P580 (start time) fallback for award year and extracts P1027 (conferred by).
  - Pairs (p:P161, ps:P161) and (p:P725, ps:P725) explicitly in VALUES.
  - Aggregates multiple characters/credit types per (film_qid, actor_qid) instead
    of dropping duplicate rows blindly.
  - Handles slug collisions in film_id deterministically (including non-ASCII titles).
  - Batches Wikipedia title -> Wikidata QID resolution with retries and redirect tracking.
  - Adds actors.csv, crew_credits.csv, other_works.csv, and film_awards.csv for fuller coverage.
"""

from __future__ import annotations

import argparse
import csv
import datetime
import os
import re
import time
import unicodedata
import urllib.parse
from collections import defaultdict
from pathlib import Path

import requests

# --- Configuration ---
USER_AGENT = os.environ.get(
    "WIKI_USER_AGENT",
    "TFIYuvathaFilmDBBuilder/1.0 (local research script; python-requests)",
)
WIKI_API = "https://en.wikipedia.org/w/api.php"
WDQS_ENDPOINT = "https://query.wikidata.org/sparql"
CHECKED_DATE = datetime.date.today().isoformat()
DEFAULT_OUT_DIR = Path("telugu_film_db")
FILM_BATCH_SIZE = 75
HTTP_TIMEOUT = 60

# (Display Name, Role Type Default, Exact English Wikipedia Title)
ACTORS: list[tuple[str, str, str]] = [
    # HEROES
    ("Prabhas", "hero", "Prabhas"),
    ("Allu Arjun", "hero", "Allu Arjun"),
    ("Jr. NTR", "hero", "N. T. Rama Rao Jr."),
    ("Ram Charan", "hero", "Ram Charan"),
    ("Mahesh Babu", "hero", "Mahesh Babu"),
    ("Pawan Kalyan", "hero", "Pawan Kalyan"),
    ("Chiranjeevi", "hero", "Chiranjeevi"),
    ("Balakrishna", "hero", "Nandamuri Balakrishna"),
    ("Nani", "hero", "Nani (actor)"),
    ("Venkatesh", "hero", "Venkatesh (actor)"),
    ("Nagarjuna", "hero", "Nagarjuna (actor)"),
    ("Vijay Deverakonda", "hero", "Vijay Deverakonda"),
    ("Ravi Teja", "hero", "Ravi Teja"),
    ("Ram Pothineni", "hero", "Ram Pothineni"),
    ("Teja Sajja", "hero", "Teja Sajja"),
    ("Naga Chaitanya", "hero", "Naga Chaitanya"),
    # HEROINES
    ("Rashmika Mandanna", "heroine", "Rashmika Mandanna"),
    ("Sai Pallavi", "heroine", "Sai Pallavi"),
    ("Anushka Shetty", "heroine", "Anushka Shetty"),
    ("Samantha", "heroine", "Samantha Ruth Prabhu"),
    ("Nayanthara", "heroine", "Nayanthara"),
    ("Mrunal Thakur", "heroine", "Mrunal Thakur"),
    ("Trisha", "heroine", "Trisha Krishnan"),
    ("Janhvi Kapoor", "heroine", "Janhvi Kapoor"),
    ("Sreeleela", "heroine", "Sreeleela"),
    ("Keerthy Suresh", "heroine", "Keerthy Suresh"),
    ("Shruti Haasan", "heroine", "Shruti Haasan"),
    ("Pooja Hegde", "heroine", "Pooja Hegde"),
    ("Kajal Aggarwal", "heroine", "Kajal Aggarwal"),
    ("Tamannaah", "heroine", "Tamannaah Bhatia"),
    ("Meenakshi Chaudhary", "heroine", "Meenakshi Chaudhary"),
    ("Krithi Shetty", "heroine", "Krithi Shetty"),
    ("Sobhita Dhulipala", "heroine", "Sobhita Dhulipala"),
    ("Nidhhi Agerwal", "heroine", "Nidhhi Agerwal"),
]

# Multi-value film properties mapped to output CSV column + separator
FILM_PROP_MAP: dict[str, tuple[str, str]] = {
    "P364": ("languages", "; "),
    "P136": ("genres", "; "),
    "P57": ("directors", ", "),
    "P162": ("producers", ", "),
    "P58": ("writers", ", "),
    "P86": ("music_directors", ", "),
    "P344": ("cinematographers", ", "),
    "P1040": ("editors", ", "),
    "P272": ("production_companies", ", "),
    "P495": ("countries", "; "),
}

CREW_PROP_LABELS: dict[str, str] = {
    "P57": "director",
    "P162": "producer",
    "P58": "screenwriter",
    "P175": "performer",
    "P86": "composer",
    "P2438": "narrator",
    "P676": "lyricist",
    "P1809": "choreographer",
}

QID_RE = re.compile(r"^Q\d+$")

session = requests.Session()
session.headers.update({"User-Agent": USER_AGENT})


def extract_id(uri: str) -> str:
    return uri.rstrip("/").split("/")[-1]


def is_qid(val: str) -> bool:
    return bool(val and QID_RE.match(val))


def clean_label(val: str | None, fallback_id: str | None = None) -> str:
    if not val:
        return ""
    s = val.strip()
    if fallback_id and s == fallback_id:
        return ""
    if is_qid(s):
        return ""
    return s


def chunks(items: list[str], size: int):
    for i in range(0, len(items), size):
        yield items[i : i + size]


def wiki_url(title: str) -> str:
    return "https://en.wikipedia.org/wiki/" + urllib.parse.quote(title.replace(" ", "_"), safe=":/(),'")


def slugify_base(title: str, year: str) -> str:
    norm = unicodedata.normalize("NFKD", title).encode("ascii", "ignore").decode("ascii")
    slug = re.sub(r"[^a-z0-9]+", "_", norm.lower()).strip("_")
    if not slug:
        slug = "film"
    yr = year if year else "tba"
    return f"{slug}_{yr}"


def assign_film_ids(films_by_qid: dict[str, dict]) -> dict[str, str]:
    """Deterministically assign unique film_id slugs across all films."""
    used: set[str] = set()
    mapping: dict[str, str] = {}
    ordered = sorted(
        films_by_qid.items(),
        key=lambda kv: (kv[1].get("year") or "9999", kv[0]),
    )
    for film_qid, info in ordered:
        title = info.get("title") or info.get("telugu_title") or film_qid
        base = slugify_base(title, info.get("year", ""))
        candidate = base
        if candidate in used:
            suffix = 2
            while f"{base}_{suffix}" in used:
                suffix += 1
            candidate = f"{base}_{suffix}"
        used.add(candidate)
        mapping[film_qid] = candidate
    return mapping


def run_wiki_api(params: dict, retries: int = 4) -> dict:
    for attempt in range(retries):
        try:
            resp = session.get(WIKI_API, params=params, timeout=30)
            if resp.status_code == 200:
                return resp.json()
            if resp.status_code in (429, 502, 503, 504):
                wait = 2 ** (attempt + 1)
                print(f"  [Wiki API {resp.status_code}] Retrying in {wait}s...")
                time.sleep(wait)
                continue
            resp.raise_for_status()
        except requests.RequestException as exc:
            wait = 2 ** (attempt + 1)
            print(f"  [Wiki API error: {exc}] Retrying in {wait}s...")
            time.sleep(wait)
    raise RuntimeError("Wikipedia API request failed after retries")


def resolve_actors_from_wikipedia(actors: list[tuple[str, str, str]]) -> dict[str, dict]:
    """Resolve Wikipedia titles to Wikidata QIDs, canonical URLs, and descriptions."""
    resolved: dict[str, dict] = {}
    titles = [wt for _, _, wt in actors]
    for batch in chunks(titles, 50):
        data = run_wiki_api(
            {
                "action": "query",
                "prop": "pageprops|description",
                "ppprop": "wikibase_item",
                "redirects": 1,
                "format": "json",
                "formatversion": 2,
                "titles": "|".join(batch),
            }
        )
        q = data.get("query", {})
        normalized = {x["from"]: x["to"] for x in q.get("normalized", [])}
        redirects = {x["from"]: x["to"] for x in q.get("redirects", [])}
        pages = {p["title"]: p for p in q.get("pages", []) if not p.get("missing")}

        for orig in batch:
            t = normalized.get(orig, orig)
            seen = set()
            while t in redirects and t not in seen:
                seen.add(t)
                t = redirects[t]
            page = pages.get(t)
            if not page:
                continue
            qid = page.get("pageprops", {}).get("wikibase_item")
            if qid:
                resolved[orig] = {
                    "qid": qid,
                    "canonical_title": page["title"],
                    "enwiki_url": wiki_url(page["title"]),
                    "wiki_description": page.get("description", ""),
                }
        time.sleep(0.25)
    return resolved


def run_sparql(query: str, retries: int = 5) -> list[dict]:
    headers = {"Accept": "application/sparql-results+json", "User-Agent": USER_AGENT}
    for attempt in range(retries):
        try:
            resp = session.post(
                WDQS_ENDPOINT,
                data={"query": query},
                headers=headers,
                timeout=HTTP_TIMEOUT,
            )
            if resp.status_code == 200:
                return resp.json()["results"]["bindings"]
            if resp.status_code in (429, 500, 502, 503, 504):
                retry_after = resp.headers.get("Retry-After")
                if retry_after and retry_after.isdigit():
                    wait = min(int(retry_after), 60)
                else:
                    wait = min(2 ** (attempt + 1), 32)
                print(f"  [WDQS {resp.status_code}] Retrying in {wait}s...")
                time.sleep(wait)
                continue
            print(f"  [WDQS {resp.status_code}] Body snippet: {resp.text[:300]}")
            resp.raise_for_status()
        except requests.RequestException as exc:
            wait = min(2 ** (attempt + 1), 32)
            print(f"  [WDQS error: {exc}] Retrying in {wait}s...")
            time.sleep(wait)
    raise RuntimeError("WDQS query failed after retries")


def parse_wikidata_date(raw: str | None, prec_raw: str | None) -> tuple[str, str, str, str]:
    """Return (year, formatted_date, precision_label, status)."""
    if not raw:
        return "", "", "unknown", "unknown"
    m = re.match(r"^[+]?(\d{4})-(\d{2})-(\d{2})", raw)
    if not m:
        return "", "", "unknown", "unknown"
    year, month, day = m.groups()
    try:
        prec = int(prec_raw) if prec_raw is not None else 9
    except ValueError:
        prec = 9

    if prec >= 11 and month != "00" and day != "00":
        iso_date = f"{year}-{month}-{day}"
        status = "upcoming" if iso_date > CHECKED_DATE else "released"
        return year, iso_date, "day", status
    if prec == 10 and month != "00":
        ym = f"{year}-{month}"
        status = "upcoming" if ym > CHECKED_DATE[:7] else "released"
        return year, ym, "month", status
    cur_year = int(CHECKED_DATE[:4])
    yr_int = int(year)
    if yr_int > cur_year:
        status = "upcoming"
    elif yr_int < cur_year:
        status = "released"
    else:
        status = "unknown"
    return year, "", "year", status


def pick_best_date(candidates: list[tuple[str, str]]) -> tuple[str, str, str, str]:
    """Prefer highest precision (day > month > year), then earliest date within that tier."""
    valid: list[tuple[int, str, str]] = []
    for raw, prec_raw in candidates:
        if not raw:
            continue
        m = re.match(r"^[+]?(\d{4}-\d{2}-\d{2})", raw)
        if not m:
            continue
        try:
            prec = int(prec_raw) if prec_raw is not None else 9
        except ValueError:
            prec = 9
        valid.append((prec, m.group(1), raw))
    if not valid:
        return "", "", "unknown", "unknown"
    valid.sort(key=lambda item: (-min(item[0], 11), item[1]))
    best_prec, _, best_raw = valid[0]
    return parse_wikidata_date(best_raw, str(best_prec))

def fetch_actor_profiles(qids: list[str]) -> dict[str, dict]:
    """Batch-fetch biographical/career profile fields for all actors."""
    profiles: dict[str, dict] = {
        qid: {
            "telugu_name": "",
            "tewiki_url": "",
            "gender": "",
            "date_of_birth": "",
            "place_of_birth": "",
            "citizenship": set(),
            "occupations": set(),
            "work_period_start": "",
            "imdb_id": "",
        }
        for qid in qids
    }
    values = " ".join(f"wd:{q}" for q in qids)

    core_q = f"""
    SELECT ?actor ?teLabel ?tewiki ?genderLabel ?dob ?dobPrec ?pobLabel ?workStart ?imdb WHERE {{
      VALUES ?actor {{ {values} }}
      OPTIONAL {{ ?actor rdfs:label ?teLabel . FILTER(LANG(?teLabel) = "te") }}
      OPTIONAL {{
        ?tewiki schema:about ?actor ;
                schema:isPartOf <https://te.wikipedia.org/> .
      }}
      OPTIONAL {{ ?actor wdt:P21 ?gender . ?gender rdfs:label ?genderLabel . FILTER(LANG(?genderLabel) = "en") }}
      OPTIONAL {{
        ?actor p:P569 ?dobStmt .
        ?dobStmt wikibase:rank ?dobRank .
        FILTER(?dobRank != wikibase:DeprecatedRank)
        ?dobStmt psv:P569 [ wikibase:timeValue ?dob ; wikibase:timePrecision ?dobPrec ] .
      }}
      OPTIONAL {{ ?actor wdt:P19 ?pob . ?pob rdfs:label ?pobLabel . FILTER(LANG(?pobLabel) = "en") }}
      OPTIONAL {{ ?actor wdt:P2031 ?workStart . }}
      OPTIONAL {{ ?actor wdt:P345 ?imdb . }}
    }}
    """
    dob_candidates: dict[str, list[tuple[str, str]]] = defaultdict(list)
    for r in run_sparql(core_q):
        qid = extract_id(r["actor"]["value"])
        p = profiles[qid]
        if not p["telugu_name"] and "teLabel" in r:
            p["telugu_name"] = r["teLabel"]["value"]
        if not p["tewiki_url"] and "tewiki" in r:
            p["tewiki_url"] = r["tewiki"]["value"]
        if not p["gender"] and "genderLabel" in r:
            p["gender"] = r["genderLabel"]["value"]
        if "dob" in r:
            dob_candidates[qid].append(
                (r["dob"]["value"], r.get("dobPrec", {}).get("value", "9"))
            )
        if not p["place_of_birth"] and "pobLabel" in r:
            p["place_of_birth"] = r["pobLabel"]["value"]
        if not p["work_period_start"] and "workStart" in r:
            m = re.match(r"^[+]?(\d{4})", r["workStart"]["value"])
            if m:
                p["work_period_start"] = m.group(1)
        if not p["imdb_id"] and "imdb" in r:
            p["imdb_id"] = r["imdb"]["value"]

    for qid, cands in dob_candidates.items():
        yr, fmt_date, _, _ = pick_best_date(cands)
        profiles[qid]["date_of_birth"] = fmt_date or yr

    multi_q = f"""
    SELECT DISTINCT ?actor ?prop ?valLabel WHERE {{
      VALUES ?actor {{ {values} }}
      VALUES ?prop {{ wdt:P27 wdt:P106 }}
      ?actor ?prop ?val .
      ?val rdfs:label ?valLabel .
      FILTER(LANG(?valLabel) = "en")
    }}
    """
    for r in run_sparql(multi_q):
        qid = extract_id(r["actor"]["value"])
        prop = extract_id(r["prop"]["value"])
        val = clean_label(r.get("valLabel", {}).get("value"))
        if not val:
            continue
        if prop == "P27":
            profiles[qid]["citizenship"].add(val)
        elif prop == "P106":
            profiles[qid]["occupations"].add(val)

    return profiles


def fetch_actor_acting_films(qid: str) -> list[dict]:
    """Fetch acting & voice credits on film items (Q11424 and subclasses), non-deprecated."""
    query = f"""
    SELECT DISTINCT ?film ?roleProp ?charLabel ?roleNoteLabel WHERE {{
      VALUES (?roleProp ?psProp) {{ (p:P161 ps:P161) (p:P725 ps:P725) }}
      ?film ?roleProp ?stmt .
      ?stmt ?psProp wd:{qid} ;
            wikibase:rank ?rank .
      FILTER(?rank != wikibase:DeprecatedRank)
      ?film wdt:P31/wdt:P279* wd:Q11424 .
      OPTIONAL {{
        ?stmt pq:P453 ?char .
        ?char rdfs:label ?charLabel .
        FILTER(LANG(?charLabel) = "en")
      }}
      OPTIONAL {{
        ?stmt pq:P3831 ?roleNote .
        ?roleNote rdfs:label ?roleNoteLabel .
        FILTER(LANG(?roleNoteLabel) = "en")
      }}
    }}
    """
    return run_sparql(query)


def fetch_actor_crew_films(qid: str) -> list[dict]:
    """Fetch non-acting crew credits on films for an actor."""
    query = f"""
    SELECT DISTINCT ?film ?roleProp WHERE {{
      VALUES (?roleProp ?psProp) {{
        (p:P57 ps:P57)
        (p:P162 ps:P162)
        (p:P58 ps:P58)
        (p:P175 ps:P175)
        (p:P86 ps:P86)
        (p:P2438 ps:P2438)
        (p:P676 ps:P676)
        (p:P1809 ps:P1809)
      }}
      ?film ?roleProp ?stmt .
      ?stmt ?psProp wd:{qid} ;
            wikibase:rank ?rank .
      FILTER(?rank != wikibase:DeprecatedRank)
      ?film wdt:P31/wdt:P279* wd:Q11424 .
    }}
    """
    return run_sparql(query)


def fetch_actor_other_works(qid: str) -> list[dict]:
    """Fetch non-film acting/voice credits (TV series, web series, specials, etc.)."""
    query = f"""
    SELECT DISTINCT ?work ?roleProp ?charLabel ?typeLabel ?date ?prec ?enwiki ?workLabel WHERE {{
      VALUES (?roleProp ?psProp) {{ (p:P161 ps:P161) (p:P725 ps:P725) }}
      ?work ?roleProp ?stmt .
      ?stmt ?psProp wd:{qid} ;
            wikibase:rank ?rank .
      FILTER(?rank != wikibase:DeprecatedRank)
      FILTER NOT EXISTS {{ ?work wdt:P31/wdt:P279* wd:Q11424 . }}
      OPTIONAL {{
        ?stmt pq:P453 ?char .
        ?char rdfs:label ?charLabel .
        FILTER(LANG(?charLabel) = "en")
      }}
      OPTIONAL {{
        ?work wdt:P31 ?type .
        ?type rdfs:label ?typeLabel .
        FILTER(LANG(?typeLabel) = "en")
      }}
      OPTIONAL {{
        ?work p:P577|p:P580 ?dstmt .
        ?dstmt wikibase:rank ?drank .
        FILTER(?drank != wikibase:DeprecatedRank)
        ?dstmt psv:P577|psv:P580 [ wikibase:timeValue ?date ; wikibase:timePrecision ?prec ] .
      }}
      OPTIONAL {{
        ?enwiki schema:about ?work ;
                schema:isPartOf <https://en.wikipedia.org/> .
      }}
      SERVICE wikibase:label {{ bd:serviceParam wikibase:language "en,te". }}
    }}
    """
    return run_sparql(query)


def fetch_actor_awards(qid: str) -> list[dict]:
    """Fetch ALL actor awards & nominations (with optional film link and award year)."""
    query = f"""
    SELECT DISTINCT ?award ?awardLabel ?result ?year ?film ?filmLabel ?conferredLabel WHERE {{
      {{
        wd:{qid} p:P166 ?stmt .
        ?stmt ps:P166 ?award ;
              wikibase:rank ?rank .
        FILTER(?rank != wikibase:DeprecatedRank)
        BIND("won" AS ?result)
      }} UNION {{
        wd:{qid} p:P1411 ?stmt .
        ?stmt ps:P1411 ?award ;
              wikibase:rank ?rank .
        FILTER(?rank != wikibase:DeprecatedRank)
        BIND("nominated" AS ?result)
      }}
      OPTIONAL {{ ?stmt pq:P1686 ?film . }}
      OPTIONAL {{ ?stmt pq:P585 ?date . }}
      OPTIONAL {{ ?stmt pq:P580 ?startDate . }}
      BIND(COALESCE(YEAR(?date), YEAR(?startDate)) AS ?year)
      OPTIONAL {{
        ?award wdt:P1027 ?conferred .
        ?conferred rdfs:label ?conferredLabel .
        FILTER(LANG(?conferredLabel) = "en")
      }}
      SERVICE wikibase:label {{ bd:serviceParam wikibase:language "en,te". }}
    }}
    """
    return run_sparql(query)


def fetch_films_metadata(film_qids: list[str]) -> tuple[dict[str, dict], list[dict]]:
    """Batch-fetch metadata & film-level awards for all unique film QIDs without Cartesian joins."""
    films: dict[str, dict] = {}
    for qid in film_qids:
        films[qid] = {
            "film_qid": qid,
            "title": "",
            "telugu_title": "",
            "year": "",
            "release_date": "",
            "date_precision": "unknown",
            "status": "unknown",
            "languages": set(),
            "genres": set(),
            "directors": set(),
            "producers": set(),
            "writers": set(),
            "music_directors": set(),
            "cinematographers": set(),
            "editors": set(),
            "production_companies": set(),
            "countries": set(),
            "runtime_minutes": "",
            "budget": "",
            "box_office": "",
            "imdb_id": "",
            "enwiki_url": "",
            "tewiki_url": "",
            "source_url": f"https://www.wikidata.org/wiki/{qid}",
            "film_awards_won_count": 0,
            "film_awards_nominated_count": 0,
        }

    film_award_rows_raw: list[dict] = []
    total_batches = (len(film_qids) + FILM_BATCH_SIZE - 1) // FILM_BATCH_SIZE

    for b_idx, batch in enumerate(chunks(film_qids, FILM_BATCH_SIZE), start=1):
        print(f"  [Film batch {b_idx}/{total_batches}] Fetching {len(batch)} films...")
        values = " ".join(f"wd:{q}" for q in batch)

        core_q = f"""
        SELECT ?film ?enLabel ?teLabel ?enwiki ?tewiki ?runtime ?imdb WHERE {{
          VALUES ?film {{ {values} }}
          OPTIONAL {{ ?film rdfs:label ?enLabel . FILTER(LANG(?enLabel) = "en") }}
          OPTIONAL {{ ?film rdfs:label ?teLabel . FILTER(LANG(?teLabel) = "te") }}
          OPTIONAL {{
            ?enwiki schema:about ?film ;
                    schema:isPartOf <https://en.wikipedia.org/> .
          }}
          OPTIONAL {{
            ?tewiki schema:about ?film ;
                    schema:isPartOf <https://te.wikipedia.org/> .
          }}
          OPTIONAL {{ ?film wdt:P2047 ?runtime . }}
          OPTIONAL {{ ?film wdt:P345 ?imdb . }}
        }}
        """
        for r in run_sparql(core_q):
            fq = extract_id(r["film"]["value"])
            info = films[fq]
            if not info["title"] and "enLabel" in r:
                info["title"] = r["enLabel"]["value"]
            if not info["telugu_title"] and "teLabel" in r:
                info["telugu_title"] = r["teLabel"]["value"]
            if not info["enwiki_url"] and "enwiki" in r:
                info["enwiki_url"] = r["enwiki"]["value"]
                info["source_url"] = r["enwiki"]["value"]
            if not info["tewiki_url"] and "tewiki" in r:
                info["tewiki_url"] = r["tewiki"]["value"]
            if not info["runtime_minutes"] and "runtime" in r:
                try:
                    rt = float(r["runtime"]["value"])
                    info["runtime_minutes"] = str(int(rt)) if rt.is_integer() else f"{rt:.1f}"
                except ValueError:
                    info["runtime_minutes"] = r["runtime"]["value"]
            if not info["imdb_id"] and "imdb" in r:
                info["imdb_id"] = r["imdb"]["value"]

        dates_q = f"""
        SELECT ?film ?date ?prec WHERE {{
          VALUES ?film {{ {values} }}
          ?film p:P577 ?stmt .
          ?stmt wikibase:rank ?rank .
          FILTER(?rank != wikibase:DeprecatedRank)
          ?stmt psv:P577 [ wikibase:timeValue ?date ; wikibase:timePrecision ?prec ] .
        }}
        """
        date_cands: dict[str, list[tuple[str, str]]] = defaultdict(list)
        for r in run_sparql(dates_q):
            fq = extract_id(r["film"]["value"])
            date_cands[fq].append((r["date"]["value"], r.get("prec", {}).get("value", "9")))
        for fq, cands in date_cands.items():
            yr, fmt_date, prec_label, status = pick_best_date(cands)
            films[fq]["year"] = yr
            films[fq]["release_date"] = fmt_date
            films[fq]["date_precision"] = prec_label
            films[fq]["status"] = status

        props_q = f"""
        SELECT DISTINCT ?film ?prop ?val ?valLabelEn ?valLabelTe WHERE {{
          VALUES ?film {{ {values} }}
          VALUES ?prop {{
            wdt:P364 wdt:P136 wdt:P57 wdt:P162 wdt:P58
            wdt:P86 wdt:P344 wdt:P1040 wdt:P272 wdt:P495
          }}
          ?film ?prop ?val .
          OPTIONAL {{ ?val rdfs:label ?valLabelEn . FILTER(LANG(?valLabelEn) = "en") }}
          OPTIONAL {{ ?val rdfs:label ?valLabelTe . FILTER(LANG(?valLabelTe) = "te") }}
        }}
        """
        for r in run_sparql(props_q):
            fq = extract_id(r["film"]["value"])
            prop = extract_id(r["prop"]["value"])
            if prop not in FILM_PROP_MAP:
                continue
            col, _ = FILM_PROP_MAP[prop]
            label = clean_label(
                r.get("valLabelEn", {}).get("value") or r.get("valLabelTe", {}).get("value")
            )
            if label:
                films[fq][col].add(label)

        money_q = f"""
        SELECT DISTINCT ?film ?prop ?amount ?unitLabel WHERE {{
          VALUES ?film {{ {values} }}
          VALUES (?prop ?psvProp) {{ (p:P2130 psv:P2130) (p:P2142 psv:P2142) }}
          ?film ?prop ?stmt .
          ?stmt wikibase:rank ?rank .
          FILTER(?rank != wikibase:DeprecatedRank)
          ?stmt ?psvProp [ wikibase:quantityAmount ?amount ; wikibase:quantityUnit ?unit ] .
          OPTIONAL {{ ?unit rdfs:label ?unitLabel . FILTER(LANG(?unitLabel) = "en") }}
        }}
        """
        money_vals: dict[tuple[str, str], list[tuple[float, str]]] = defaultdict(list)
        for r in run_sparql(money_q):
            fq = extract_id(r["film"]["value"])
            prop = extract_id(r["prop"]["value"])
            try:
                amt = float(r["amount"]["value"])
            except ValueError:
                continue
            unit = clean_label(r.get("unitLabel", {}).get("value"))
            money_vals[(fq, prop)].append((amt, unit))

        for (fq, prop), vals in money_vals.items():
            by_unit: dict[str, float] = {}
            for amt, unit in vals:
                if unit not in by_unit or amt > by_unit[unit]:
                    by_unit[unit] = amt
            parts = []
            for unit in sorted(by_unit):
                amt = by_unit[unit]
                amt_str = f"{int(amt)}" if amt.is_integer() else f"{amt:.2f}"
                parts.append(f"{amt_str} {unit}".strip())
            formatted = "; ".join(parts)
            if prop == "P2130":
                films[fq]["budget"] = formatted
            elif prop == "P2142":
                films[fq]["box_office"] = formatted

        fa_q = f"""
        SELECT DISTINCT ?film ?award ?awardLabel ?result ?year ?recipientLabel WHERE {{
          VALUES ?film {{ {values} }}
          {{
            ?film p:P166 ?stmt .
            ?stmt ps:P166 ?award ;
                  wikibase:rank ?rank .
            FILTER(?rank != wikibase:DeprecatedRank)
            BIND("won" AS ?result)
          }} UNION {{
            ?film p:P1411 ?stmt .
            ?stmt ps:P1411 ?award ;
                  wikibase:rank ?rank .
            FILTER(?rank != wikibase:DeprecatedRank)
            BIND("nominated" AS ?result)
          }}
          OPTIONAL {{ ?stmt pq:P585 ?date . }}
          OPTIONAL {{ ?stmt pq:P580 ?startDate . }}
          BIND(COALESCE(YEAR(?date), YEAR(?startDate)) AS ?year)
          OPTIONAL {{
            ?stmt pq:P1346 ?recipient .
            ?recipient rdfs:label ?recipientLabel .
            FILTER(LANG(?recipientLabel) = "en")
          }}
          SERVICE wikibase:label {{ bd:serviceParam wikibase:language "en,te". }}
        }}
        """
        for r in run_sparql(fa_q):
            fq = extract_id(r["film"]["value"])
            award_qid = extract_id(r["award"]["value"])
            award_label = clean_label(r.get("awardLabel", {}).get("value"), award_qid)
            if not award_label:
                continue
            film_award_rows_raw.append(
                {
                    "film_qid": fq,
                    "award_qid": award_qid,
                    "award": award_label,
                    "result": r["result"]["value"],
                    "year": r.get("year", {}).get("value", ""),
                    "winner_or_nominee": clean_label(r.get("recipientLabel", {}).get("value")),
                }
            )

        time.sleep(0.3)

    for info in films.values():
        if not info["title"] and info["telugu_title"]:
            info["title"] = info["telugu_title"]

    return films, film_award_rows_raw


def write_csv(path: Path, fieldnames: list[str], rows: list[dict]) -> None:
    with path.open("w", newline="", encoding="utf-8") as f:
        writer = csv.DictWriter(f, fieldnames=fieldnames, extrasaction="ignore")
        writer.writeheader()
        writer.writerows(rows)

def main() -> None:
    parser = argparse.ArgumentParser(description="Build Telugu film CSV database from Wikipedia + Wikidata.")
    parser.add_argument("--out-dir", type=Path, default=DEFAULT_OUT_DIR, help="Output directory for CSV files.")
    args = parser.parse_args()
    out_dir: Path = args.out_dir
    out_dir.mkdir(parents=True, exist_ok=True)

    print(f"Checking date: {CHECKED_DATE}")
    print(f"Output directory: {out_dir.resolve()}")
    print(f"Step 1/5: Resolving {len(ACTORS)} actors via English Wikipedia API...")
    wiki_map = resolve_actors_from_wikipedia(ACTORS)
    resolved_actors: list[tuple[str, str, str, dict]] = []
    for name, default_role, wt in ACTORS:
        meta = wiki_map.get(wt)
        if not meta:
            print(f"  ! Could not find Wikidata QID for {name} ({wt}), skipping.")
            continue
        resolved_actors.append((name, default_role, wt, meta))
    print(f"  Resolved {len(resolved_actors)}/{len(ACTORS)} actors.")

    print("Step 2/5: Fetching actor profiles from Wikidata...")
    all_actor_qids = [meta["qid"] for _, _, _, meta in resolved_actors]
    profiles = fetch_actor_profiles(all_actor_qids)
    time.sleep(0.3)

    print("Step 3/5: Fetching acting credits, crew credits, non-film works, and actor awards...")
    cast_agg: dict[tuple[str, str], dict] = {}
    crew_seen: set[tuple[str, str, str]] = set()
    crew_raw: list[dict] = []
    other_works_agg: dict[tuple[str, str], dict] = {}
    award_seen: set[tuple[str, str, str, str, str]] = set()
    award_raw: list[dict] = []
    award_film_labels: dict[str, str] = {}
    all_film_qids: set[str] = set()

    for idx, (name, default_role, wt, meta) in enumerate(resolved_actors, start=1):
        qid = meta["qid"]
        print(f"  [{idx}/{len(resolved_actors)}] {name} ({qid})...")

        act_rows = fetch_actor_acting_films(qid)
        for r in act_rows:
            fq = extract_id(r["film"]["value"])
            all_film_qids.add(fq)
            rp = extract_id(r["roleProp"]["value"])
            ctype = "voice" if rp == "P725" else "cast"
            key = (fq, qid)
            if key not in cast_agg:
                cast_agg[key] = {
                    "film_qid": fq,
                    "actor_qid": qid,
                    "actor_name": name,
                    "default_role": default_role,
                    "credit_types": set(),
                    "characters": set(),
                    "role_notes": set(),
                }
            cast_agg[key]["credit_types"].add(ctype)
            ch = clean_label(r.get("charLabel", {}).get("value"))
            if ch:
                cast_agg[key]["characters"].add(ch)
            rn = clean_label(r.get("roleNoteLabel", {}).get("value"))
            if rn:
                cast_agg[key]["role_notes"].add(rn)

        crew_rows_i = fetch_actor_crew_films(qid)
        for r in crew_rows_i:
            fq = extract_id(r["film"]["value"])
            rp = extract_id(r["roleProp"]["value"])
            role_name = CREW_PROP_LABELS.get(rp, rp)
            ckey = (fq, qid, role_name)
            if ckey in crew_seen:
                continue
            crew_seen.add(ckey)
            all_film_qids.add(fq)
            crew_raw.append(
                {
                    "film_qid": fq,
                    "actor_qid": qid,
                    "actor_name": name,
                    "crew_role": role_name,
                }
            )

        other_rows_i = fetch_actor_other_works(qid)
        for r in other_rows_i:
            wq = extract_id(r["work"]["value"])
            wtitle = clean_label(r.get("workLabel", {}).get("value"), wq)
            if not wtitle:
                continue
            rp = extract_id(r["roleProp"]["value"])
            ctype = "voice" if rp == "P725" else "cast"
            okey = (wq, qid)
            if okey not in other_works_agg:
                other_works_agg[okey] = {
                    "work_qid": wq,
                    "work_title": wtitle,
                    "work_types": set(),
                    "date_cands": [],
                    "actor_qid": qid,
                    "actor_name": name,
                    "credit_types": set(),
                    "characters": set(),
                    "source_url": r.get("enwiki", {}).get("value") or f"https://www.wikidata.org/wiki/{wq}",
                }
            ow = other_works_agg[okey]
            ow["credit_types"].add(ctype)
            wt_label = clean_label(r.get("typeLabel", {}).get("value"))
            if wt_label:
                ow["work_types"].add(wt_label)
            ch = clean_label(r.get("charLabel", {}).get("value"))
            if ch:
                ow["characters"].add(ch)
            if "date" in r:
                ow["date_cands"].append((r["date"]["value"], r.get("prec", {}).get("value", "9")))

        aw_rows_i = fetch_actor_awards(qid)
        for r in aw_rows_i:
            award_qid = extract_id(r["award"]["value"])
            award_label = clean_label(r.get("awardLabel", {}).get("value"), award_qid)
            if not award_label:
                continue
            result = r["result"]["value"]
            year = r.get("year", {}).get("value", "")
            film_qid = extract_id(r["film"]["value"]) if "film" in r else ""
            if film_qid:
                flabel = clean_label(r.get("filmLabel", {}).get("value"), film_qid)
                if flabel:
                    award_film_labels[film_qid] = flabel
            akey = (qid, award_qid, result, year, film_qid)
            if akey in award_seen:
                continue
            award_seen.add(akey)
            award_raw.append(
                {
                    "actor_qid": qid,
                    "actor_name": name,
                    "award_qid": award_qid,
                    "award": award_label,
                    "result": result,
                    "year": year,
                    "film_qid": film_qid,
                    "conferred_by": clean_label(r.get("conferredLabel", {}).get("value")),
                    "source_url": f"https://www.wikidata.org/wiki/{qid}",
                }
            )

        actor_film_cnt = sum(1 for (fq, aq) in cast_agg if aq == qid)
        actor_crew_cnt = sum(1 for c in crew_raw if c["actor_qid"] == qid)
        actor_other_cnt = sum(1 for (wq, aq) in other_works_agg if aq == qid)
        actor_aw_cnt = sum(1 for a in award_raw if a["actor_qid"] == qid)
        print(
            f"     acting={actor_film_cnt} crew={actor_crew_cnt} other={actor_other_cnt} awards={actor_aw_cnt}"
        )
        time.sleep(0.25)

    award_only_film_qids = {
        a["film_qid"] for a in award_raw if a["film_qid"] and a["film_qid"] not in all_film_qids
    }
    all_lookup_qids = sorted(all_film_qids | award_only_film_qids)
    print(f"Step 4/5: Fetching metadata & film awards for {len(all_lookup_qids)} unique films...")
    films_by_qid, film_award_rows_raw = fetch_films_metadata(all_lookup_qids)

    valid_film_qids = {
        fq for fq, info in films_by_qid.items()
        if info["title"] and not is_qid(info["title"])
    }
    films_valid = {fq: info for fq, info in films_by_qid.items() if fq in valid_film_qids}
    film_id_map = assign_film_ids(films_valid)

    fa_seen: set[tuple[str, str, str, str, str]] = set()
    film_award_rows: list[dict] = []
    for fa in film_award_rows_raw:
        fq = fa["film_qid"]
        if fq not in films_valid:
            continue
        key = (fq, fa["award_qid"], fa["result"], fa["year"], fa["winner_or_nominee"])
        if key in fa_seen:
            continue
        fa_seen.add(key)
        if fa["result"] == "won":
            films_valid[fq]["film_awards_won_count"] += 1
        else:
            films_valid[fq]["film_awards_nominated_count"] += 1
        film_award_rows.append(
            {
                "film_id": film_id_map[fq],
                "film_qid": fq,
                "film_title": films_valid[fq]["title"],
                "award_qid": fa["award_qid"],
                "award": fa["award"],
                "result": fa["result"],
                "year": fa["year"],
                "winner_or_nominee": fa["winner_or_nominee"],
                "source_url": films_valid[fq]["source_url"],
                "checked_date": CHECKED_DATE,
            }
        )

    film_rows: list[dict] = []
    for fq, info in sorted(
        films_valid.items(),
        key=lambda kv: (kv[1]["year"] or "9999", kv[1]["title"].lower(), kv[0]),
    ):
        row = {
            "film_id": film_id_map[fq],
            "film_qid": fq,
            "title": info["title"],
            "telugu_title": info["telugu_title"],
            "year": info["year"],
            "release_date": info["release_date"],
            "date_precision": info["date_precision"],
            "status": info["status"],
        }
        for col, sep in FILM_PROP_MAP.values():
            row[col] = sep.join(sorted(info[col]))
        row.update(
            {
                "runtime_minutes": info["runtime_minutes"],
                "budget": info["budget"],
                "box_office": info["box_office"],
                "imdb_id": info["imdb_id"],
                "enwiki_url": info["enwiki_url"],
                "tewiki_url": info["tewiki_url"],
                "source_url": info["source_url"],
                "film_awards_won_count": info["film_awards_won_count"],
                "film_awards_nominated_count": info["film_awards_nominated_count"],
                "checked_date": CHECKED_DATE,
            }
        )
        film_rows.append(row)

    cast_rows: list[dict] = []
    actor_cast_stats: dict[str, dict[str, int]] = defaultdict(
        lambda: {"total": 0, "released": 0, "upcoming": 0, "unknown": 0}
    )
    for (fq, aq), c in cast_agg.items():
        if fq not in films_valid:
            continue
        finfo = films_valid[fq]
        actor_cast_stats[aq]["total"] += 1
        actor_cast_stats[aq][finfo["status"]] += 1
        cast_rows.append(
            {
                "film_id": film_id_map[fq],
                "film_qid": fq,
                "film_title": finfo["title"],
                "year": finfo["year"],
                "actor_qid": aq,
                "actor_name": c["actor_name"],
                "default_role": c["default_role"],
                "credit_type": ";".join(sorted(c["credit_types"])),
                "character": " / ".join(sorted(c["characters"])),
                "role_notes": "; ".join(sorted(c["role_notes"])),
                "source_url": finfo["source_url"],
                "checked_date": CHECKED_DATE,
            }
        )
    cast_rows.sort(key=lambda r: (r["actor_name"].lower(), r["year"] or "9999", r["film_title"].lower()))

    crew_rows: list[dict] = []
    actor_crew_counts: dict[str, int] = defaultdict(int)
    for c in crew_raw:
        fq = c["film_qid"]
        if fq not in films_valid:
            continue
        finfo = films_valid[fq]
        actor_crew_counts[c["actor_qid"]] += 1
        crew_rows.append(
            {
                "film_id": film_id_map[fq],
                "film_qid": fq,
                "film_title": finfo["title"],
                "year": finfo["year"],
                "actor_qid": c["actor_qid"],
                "actor_name": c["actor_name"],
                "crew_role": c["crew_role"],
                "source_url": finfo["source_url"],
                "checked_date": CHECKED_DATE,
            }
        )
    crew_rows.sort(
        key=lambda r: (r["actor_name"].lower(), r["year"] or "9999", r["film_title"].lower(), r["crew_role"])
    )

    other_work_rows: list[dict] = []
    actor_other_counts: dict[str, int] = defaultdict(int)
    for (wq, aq), ow in other_works_agg.items():
        yr, fmt_date, _, _ = pick_best_date(ow["date_cands"])
        actor_other_counts[aq] += 1
        other_work_rows.append(
            {
                "work_qid": wq,
                "work_title": ow["work_title"],
                "work_type": "; ".join(sorted(ow["work_types"])),
                "year": yr,
                "release_date": fmt_date,
                "actor_qid": aq,
                "actor_name": ow["actor_name"],
                "credit_type": ";".join(sorted(ow["credit_types"])),
                "character": " / ".join(sorted(ow["characters"])),
                "source_url": ow["source_url"],
                "checked_date": CHECKED_DATE,
            }
        )
    other_work_rows.sort(key=lambda r: (r["actor_name"].lower(), r["year"] or "9999", r["work_title"].lower()))

    award_rows: list[dict] = []
    actor_award_stats: dict[str, dict[str, int]] = defaultdict(lambda: {"won": 0, "nominated": 0})
    for a in award_raw:
        fq = a["film_qid"]
        actor_award_stats[a["actor_qid"]][a["result"]] += 1
        award_rows.append(
            {
                "actor_qid": a["actor_qid"],
                "actor_name": a["actor_name"],
                "award_qid": a["award_qid"],
                "award": a["award"],
                "result": a["result"],
                "year": a["year"],
                "film_id": film_id_map.get(fq, ""),
                "film_qid": fq,
                "film_title": films_valid[fq]["title"] if fq in films_valid else award_film_labels.get(fq, ""),
                "conferred_by": a["conferred_by"],
                "source_url": a["source_url"],
                "checked_date": CHECKED_DATE,
            }
        )
    award_rows.sort(
        key=lambda r: (r["actor_name"].lower(), r["year"] or "9999", r["result"], r["award"].lower())
    )

    film_award_rows.sort(
        key=lambda r: (r["year"] or "9999", r["film_title"].lower(), r["result"], r["award"].lower())
    )

    actor_rows: list[dict] = []
    for name, default_role, wt, meta in resolved_actors:
        qid = meta["qid"]
        prof = profiles[qid]
        cs = actor_cast_stats[qid]
        aws = actor_award_stats[qid]
        actor_rows.append(
            {
                "actor_qid": qid,
                "display_name": name,
                "default_role": default_role,
                "wiki_title": meta["canonical_title"],
                "enwiki_url": meta["enwiki_url"],
                "tewiki_url": prof["tewiki_url"],
                "telugu_name": prof["telugu_name"],
                "description": meta["wiki_description"],
                "gender": prof["gender"],
                "date_of_birth": prof["date_of_birth"],
                "place_of_birth": prof["place_of_birth"],
                "citizenship": "; ".join(sorted(prof["citizenship"])),
                "occupations": "; ".join(sorted(prof["occupations"])),
                "work_period_start": prof["work_period_start"],
                "imdb_id": prof["imdb_id"],
                "film_count": cs["total"],
                "released_film_count": cs["released"],
                "upcoming_film_count": cs["upcoming"],
                "unknown_status_film_count": cs["unknown"],
                "crew_credit_count": actor_crew_counts[qid],
                "other_work_count": actor_other_counts[qid],
                "awards_won_count": aws["won"],
                "awards_nominated_count": aws["nominated"],
                "checked_date": CHECKED_DATE,
            }
        )

    print("Step 5/5: Writing CSV files...")
    write_csv(
        out_dir / "actors.csv",
        [
            "actor_qid", "display_name", "default_role", "wiki_title",
            "enwiki_url", "tewiki_url", "telugu_name", "description",
            "gender", "date_of_birth", "place_of_birth", "citizenship",
            "occupations", "work_period_start", "imdb_id",
            "film_count", "released_film_count", "upcoming_film_count",
            "unknown_status_film_count", "crew_credit_count", "other_work_count",
            "awards_won_count", "awards_nominated_count", "checked_date",
        ],
        actor_rows,
    )
    write_csv(
        out_dir / "films.csv",
        [
            "film_id", "film_qid", "title", "telugu_title",
            "year", "release_date", "date_precision", "status",
            "languages", "genres", "directors", "producers", "writers",
            "music_directors", "cinematographers", "editors",
            "production_companies", "countries",
            "runtime_minutes", "budget", "box_office", "imdb_id",
            "enwiki_url", "tewiki_url", "source_url",
            "film_awards_won_count", "film_awards_nominated_count", "checked_date",
        ],
        film_rows,
    )
    write_csv(
        out_dir / "cast.csv",
        [
            "film_id", "film_qid", "film_title", "year",
            "actor_qid", "actor_name", "default_role",
            "credit_type", "character", "role_notes", "source_url", "checked_date",
        ],
        cast_rows,
    )
    write_csv(
        out_dir / "crew_credits.csv",
        [
            "film_id", "film_qid", "film_title", "year",
            "actor_qid", "actor_name", "crew_role", "source_url", "checked_date",
        ],
        crew_rows,
    )
    write_csv(
        out_dir / "other_works.csv",
        [
            "work_qid", "work_title", "work_type", "year", "release_date",
            "actor_qid", "actor_name", "credit_type", "character",
            "source_url", "checked_date",
        ],
        other_work_rows,
    )
    write_csv(
        out_dir / "awards.csv",
        [
            "actor_qid", "actor_name", "award_qid", "award", "result", "year",
            "film_id", "film_qid", "film_title", "conferred_by", "source_url", "checked_date",
        ],
        award_rows,
    )
    write_csv(
        out_dir / "film_awards.csv",
        [
            "film_id", "film_qid", "film_title", "award_qid", "award", "result",
            "year", "winner_or_nominee", "source_url", "checked_date",
        ],
        film_award_rows,
    )

    print("\nDone! Summary:")
    print(f"  actors.csv       : {len(actor_rows)} rows")
    print(f"  films.csv        : {len(film_rows)} rows")
    print(f"  cast.csv         : {len(cast_rows)} rows")
    print(f"  crew_credits.csv : {len(crew_rows)} rows")
    print(f"  other_works.csv  : {len(other_work_rows)} rows")
    print(f"  awards.csv       : {len(award_rows)} rows")
    print(f"  film_awards.csv  : {len(film_award_rows)} rows")


if __name__ == "__main__":
    main()