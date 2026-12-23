/**
 * Canonical Tenglish UI dialogues extracted verbatim from prototype/ (23 Stitch screens).
 * RULE: Do not invent new Tenglish lines. No Telugu script.
 */
export interface DialogueEntry {
  text: string;
  movie?: string;
}

export const DIALOGUES = {
  homeTagline: 'Mee hero kosam entha dooram veltav?',
  entryStreak: { text: 'Roju vasthunnav ga, super.' } satisfies DialogueEntry,
  entryReturn: { text: 'Boss is back!', movie: 'Khaidi No. 150' } satisfies DialogueEntry,

  heroSelectPrompt: 'Nee hero evaro cheppu.',
  oathTemplate: { text: '[username] ane nenu...', movie: 'Bharat Ane Nenu' } satisfies DialogueEntry,
  oathBalakrishna: { text: 'Jai Balayya!' } satisfies DialogueEntry,

  matchmaking: {
    searching: { text: 'Nee range rival kosam chustunnam.' },
    wait: { text: 'Konchem aagu, vasthunnadu.' },
    found: { text: 'Dorikadu.' },
  },

  faceOffIntro: { text: 'Thaggede Le.', movie: 'Pushpa' } satisfies DialogueEntry,

  quiz: {
    rivalAnswered: { text: 'Vaadu already pettesadu.' },
    correctPool: [
      { text: 'Atluntadi manathoni!', movie: 'DJ Tillu' },
      { text: 'Correct ga kottav.' },
      { text: 'Idi nee subject eh.' },
    ] satisfies DialogueEntry[],
    wrongPool: [
      { text: 'Ayyo, miss ayyindi.' },
      { text: 'Konchem lo poyindi.' },
      { text: 'Guess baagundi, answer kaadu.' },
    ] satisfies DialogueEntry[],
    streak3: { text: 'Nenu trend follow avvanu, set chesta.', movie: 'Gabbar Singh' } satisfies DialogueEntry,
    sameChoice: { text: 'Anthega, anthega!', movie: 'F2' } satisfies DialogueEntry,
    timeout: { text: 'Time aipoyindi ra.' },
    interval: { text: 'Inka second half undi.' },
    climax: { text: 'Okkokkarini kaadu Sher Khan...', movie: 'Magadheera' } satisfies DialogueEntry,
  },

  result: {
    win: { text: 'Dimma thirigi mind block!', movie: 'Pokiri' } satisfies DialogueEntry,
    narrowWin: { text: 'Gundelu aagipoyayi kada.' } satisfies DialogueEntry,
    perfect: { text: 'Never before, ever after!', movie: 'Sarileru Neekevvaru' } satisfies DialogueEntry,
    loss: { text: 'Ee roju vaadidi. Repu needi.' } satisfies DialogueEntry,
    narrowLoss: { text: 'Okka question lo poyindi.' } satisfies DialogueEntry,
    rematchCta: 'Malli chuskundama?',
    breakingTemplate: 'BREAKING: [username] ki cinema pichi confirm',
    breakingTicker: 'Rival inka shock lone unnadu',
    reportRemark: 'Chaduvu lo ela unna, cinema lo topper.',
    storyChallenge: 'Nenu gelicha. Nee hero sangathi enti?',
  },

  rankingsOffline: 'Signal interval teesukundi.',
  rankOneChant: { text: 'Jai Mahishmati!', movie: 'Baahubali' } satisfies DialogueEntry,

  profileEmptyHistory: 'Inka bomma padaledu.',

  studioTagline: 'Ikkada nuvve director.',
  dreamCast: {
    overBudget: { text: 'Budget daatipoyindi ra.' },
    done: { text: 'Cast chusthene hit kala kanipisthondi.' },
    share: { text: 'Feel my love.', movie: 'Arya' } satisfies DialogueEntry,
  },
  draft: {
    yourTurn: 'Nee turn. Tondaraga.',
    taken: 'Vaadu kottesadu.',
    bothReady: 'Rendu bommalu ready. Janam cheppali.',
  },
  dialogueFactory: {
    empty: 'Pen pattu, punch raayi.',
    submitted: 'Punch padindi.',
  },
  multiverse: {
    agreed: 'Janam oppesukunnaru.',
    rejected: 'Okkaru kuda oppukoledu.',
  },
  flopDoctor: {
    prompt: 'Second half ki treatment kavali.',
    submitted: 'Ippudu hundred days pakka.',
  },
  fanCourt: {
    opening: 'Order! Order! Front bench silent.',
    verdict: 'Case close. Nuvve gelichav.',
  },
  releaseClash: {
    opening: 'Release roju vachesindi.',
    emptyHall: 'Parledu, OTT lo chuskuntaru.',
  },
} as const;

export const COMMENT_CHIPS = [
  { key: 'fdfs', text: 'Idi theesthe nenu FDFS.' },
  { key: 'producer_pareshan', text: 'Producer pareshan avuthadu.' },
  { key: 'trailer_when', text: 'Trailer eppudu vadultunnav?' },
  { key: 'ticket_save', text: 'Naaku oka ticket pakkana pettu.' },
  { key: 'budget_who', text: 'Idea bagundi, budget evadisthadu?' },
] as const;