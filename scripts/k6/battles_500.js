import http from 'k6/http';
import ws from 'k6/ws';
import { check, sleep } from 'k6';
import { Counter, Trend } from 'k6/metrics';

// Usage: k6 run --summary-trend-stats="avg,min,med,p(90),p(95),p(99),max" -e BASE_URL=http://127.0.0.1:8090 -e WS_URL=ws://127.0.0.1:8090/ws -e BATTLES=500 scripts/k6/battles_500.js
const BASE_URL = __ENV.BASE_URL || 'http://localhost:5173';
const WS_URL = __ENV.WS_URL || 'ws://localhost:5173/ws';
const VUS = Number(__ENV.BATTLES || 500);

const battlesCompleted = new Counter('battles_completed');
const battlesFailed = new Counter('battles_failed');
const errGuest429 = new Counter('err_guest_429');
const errGuestOther = new Counter('err_guest_other');
const errBotCreate = new Counter('err_bot_create');
const errWsConnect = new Counter('err_ws_connect');
const errWsTimeout = new Counter('err_ws_timeout');
const errResultFetch = new Counter('err_result_fetch');
const guestCreateMs = new Trend('guest_create_ms');
const botCreateMs = new Trend('bot_create_ms');
const wsConnectMs = new Trend('ws_connect_ms');
const answerAckMs = new Trend('answer_ack_ms');
const roundRevealMs = new Trend('round_reveal_ms');
const resultFetchMs = new Trend('result_fetch_ms');
const battleTotalMs = new Trend('battle_total_ms');

export const options = {
  scenarios: {
    simultaneous_battles: {
      executor: 'per-vu-iterations',
      vus: VUS,
      iterations: 1,
      maxDuration: '4m',
    },
  },
};

export function setup() {
  const res = http.get(`${BASE_URL}/api/v1/heroes`);
  check(res, { 'heroes 200': (r) => r.status === 200 });
  const body = JSON.parse(res.body);
  return { heroId: body.heroes[0].id };
}

export default function (data) {
  const tBattle = Date.now();
  // Spread initial wave slightly over 0-2s like a simultaneous match rush.
  sleep(Math.random() * 2.0);
  const handle = `LOAD_${__VU}_${Math.floor(1000 + Math.random() * 8999)}`;
  const tG = Date.now();
  const guestRes = http.post(
    `${BASE_URL}/api/v1/auth/guest`,
    JSON.stringify({ handle, heroId: data.heroId }),
    { headers: { 'Content-Type': 'application/json' } }
  );
  guestCreateMs.add(Date.now() - tG);
  if (guestRes.status !== 201) {
    if (guestRes.status === 429) errGuest429.add(1);
    else errGuestOther.add(1);
    battlesFailed.add(1);
    return;
  }

  const tB = Date.now();
  const botRes = http.post(`${BASE_URL}/api/v1/battles/bot`, JSON.stringify({}), {
    headers: { 'Content-Type': 'application/json' },
  });
  botCreateMs.add(Date.now() - tB);
  if (botRes.status !== 201) {
    errBotCreate.add(1);
    battlesFailed.add(1);
    return;
  }
  const battleId = JSON.parse(botRes.body).battleId;
  const startConn = Date.now();
  let completed = false;
  const answerSentAt = {};
  const acked = {};

  const wsRes = ws.connect(WS_URL, {}, function (socket) {
    socket.on('open', () => {
      wsConnectMs.add(Date.now() - startConn);
      socket.send(JSON.stringify({ type: 'battle.join', eventId: `j-${__VU}`, roomId: battleId, payload: {} }));
    });
    socket.on('message', (raw) => {
      const msg = JSON.parse(raw);
      if (msg.type === 'battle.round_start') {
        const rnd = msg.payload.round;
        const evId = `a-${__VU}-${rnd}`;
        answerSentAt[rnd] = Date.now();
        acked[evId] = rnd;
        socket.send(JSON.stringify({
          type: 'battle.answer',
          eventId: evId,
          roomId: battleId,
          payload: { round: rnd, option: 'A' },
        }));
      } else if (msg.type === 'ack' && msg.eventId && acked[msg.eventId] !== undefined) {
        const rnd = acked[msg.eventId];
        delete acked[msg.eventId];
        if (answerSentAt[rnd]) {
          answerAckMs.add(Date.now() - answerSentAt[rnd]);
        }
      } else if (msg.type === 'battle.round_reveal') {
        const rnd = msg.payload.round;
        if (answerSentAt[rnd]) {
          roundRevealMs.add(Date.now() - answerSentAt[rnd]);
          delete answerSentAt[rnd];
        }
      } else if (msg.type === 'battle.finished') {
        completed = true;
        socket.close();
      }
    });
    socket.setTimeout(() => {
      if (!completed) errWsTimeout.add(1);
      socket.close();
    }, 150000);
  });

  if (!wsRes || wsRes.status !== 101) {
    errWsConnect.add(1);
    battlesFailed.add(1);
    return;
  }
  if (completed) {
    const t0 = Date.now();
    const res = http.get(`${BASE_URL}/api/v1/battles/${battleId}/result`);
    resultFetchMs.add(Date.now() - t0);
    if (res.status === 200) {
      battlesCompleted.add(1);
      battleTotalMs.add(Date.now() - tBattle);
    } else {
      errResultFetch.add(1);
      battlesFailed.add(1);
    }
  } else {
    battlesFailed.add(1);
  }
}