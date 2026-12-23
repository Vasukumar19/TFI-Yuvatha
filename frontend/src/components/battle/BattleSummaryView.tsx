import { Link } from 'react-router-dom';
import { DIALOGUES } from '../../data/dialogues';
import { useLiveDialogues } from '../../lib/liveDialogues';
import type { FinishedPayload, PlayerCard, RematchView } from '../../lib/api';

interface Props {
  battleId: string;
  me: PlayerCard;
  opponent: PlayerCard;
  result: FinishedPayload;
  rematch: RematchView | null;
  rematchBusy: boolean;
  onRematch: (action: 'request' | 'accept' | 'decline') => void;
}

export function BattleSummaryView({ battleId, me, opponent, result, rematch, rematchBusy, onRematch }: Props) {
  const liveD = useLiveDialogues();
  const stripSum = result.roundStrip.reduce((a, r) => a + r.points, 0);
  const diff = Math.abs(result.scores.me - result.scores.rival);
  const headline = result.isDraw
    ? 'DRAW MATCH'
    : result.isWinner
      ? result.reason === 'forfeit'
        ? 'FORFEIT WIN'
        : 'VICTORY'
      : result.reason === 'forfeit'
        ? 'FORFEIT LOSS'
        : 'DEFEAT';

  const dialogue = result.isDraw
    ? null
    : result.isWinner
      ? result.correctCount.me === 5 && result.scores.me >= 700
        ? { text: liveD.getText('result.perfect', DIALOGUES.result.perfect.text), movie: liveD.getMovie('result.perfect', DIALOGUES.result.perfect.movie) }
        : diff <= 50
          ? { text: liveD.getText('result.narrowWin', DIALOGUES.result.narrowWin.text) }
          : { text: liveD.getText('result.win', DIALOGUES.result.win.text), movie: liveD.getMovie('result.win', DIALOGUES.result.win.movie) }
      : diff <= 50
        ? { text: liveD.getText('result.narrowLoss', DIALOGUES.result.narrowLoss.text) }
        : { text: liveD.getText('result.loss', DIALOGUES.result.loss.text) };

  const reasonLabel =
    result.reason === 'tie_time'
      ? 'WON ON TIE-BREAK (FASTER CORRECT TIME)'
      : result.reason === 'forfeit'
        ? `FORFEITED BY ${result.forfeitedByHandle ?? opponent.handle}`
        : result.reason === 'draw'
          ? 'EQUAL SCORE & TIME'
          : '5 ROUNDS COMPLETED';

  return (
    <div className="flex-1 flex flex-col gap-gutter-md px-gutter-md py-gutter-md">
      <section
        className={`border-[3px] border-ink-brown ink-shadow p-gutter-lg text-center flex flex-col gap-gutter-xs ${
          result.isDraw
            ? 'bg-mustard text-on-mustard'
            : result.isWinner
              ? 'bg-deep-teal text-on-deep-teal'
              : 'bg-poster-red text-on-poster-red'
        }`}
      >
        <span className="font-label text-label-sm uppercase">{reasonLabel}</span>
        <h2 className="font-headline text-display-lg uppercase leading-none">{headline}</h2>
        {dialogue && (
          <p className="font-body text-body-lg font-bold mt-gutter-xs">
            {dialogue.text}
            {'movie' in dialogue && dialogue.movie ? ` (${dialogue.movie})` : ''}
          </p>
        )}
      </section>

      {(result.isBot || !result.isRanked) && (
        <p className="bg-mustard text-on-mustard border-2 border-ink-brown p-gutter-sm font-label text-label-sm uppercase text-center">
          {result.isBot
            ? 'BOT PRACTICE • 0 RANKING POINTS'
            : 'UNRANKED MATCH • GUESTS DO NOT EARN PUBLIC RANKING POINTS'}
        </p>
      )}

      <section className="bg-light-card border-2 border-ink-brown ink-shadow p-gutter-md grid grid-cols-2 gap-gutter-md text-center">
        <div className="border-r-2 border-dashed border-ink-brown pr-gutter-sm min-w-0">
          <p className="font-label text-label-sm uppercase text-poster-red truncate">{me.handle}</p>
          <p className="font-headline text-display-lg tabular-nums leading-none mt-gutter-xs">{result.scores.me}</p>
          <p className="font-body text-body-md text-muted-ink tabular-nums mt-gutter-xs">
            {result.correctCount.me}/5 • {(result.correctResponseMs.me / 1000).toFixed(1)}s
          </p>
        </div>
        <div className="min-w-0">
          <p className="font-label text-label-sm uppercase text-deep-teal truncate">
            {opponent.handle} {opponent.isBot ? '(BOT)' : ''}
          </p>
          <p className="font-headline text-display-lg tabular-nums leading-none mt-gutter-xs">{result.scores.rival}</p>
          <p className="font-body text-body-md text-muted-ink tabular-nums mt-gutter-xs">
            {result.correctCount.rival}/5 • {(result.correctResponseMs.rival / 1000).toFixed(1)}s
          </p>
        </div>
      </section>

      {result.roundStrip.length > 0 && (
        <section className="bg-light-card border-2 border-ink-brown p-gutter-md flex flex-col gap-gutter-sm">
          <div className="flex items-center justify-between">
            <span className="font-label text-label-sm uppercase text-muted-ink">ROUND TOTALS</span>
            <span className="font-label text-label-sm uppercase tabular-nums">SUM: {stripSum}</span>
          </div>
          <div className="grid grid-cols-5 gap-gutter-xs">
            {result.roundStrip.map((r) => (
              <div
                key={r.round}
                className={`border-2 border-ink-brown p-gutter-xs text-center ${
                  r.status === 'correct'
                    ? 'bg-deep-teal text-on-deep-teal'
                    : r.status === 'wrong'
                      ? 'bg-poster-red text-on-poster-red'
                      : 'bg-cream text-ink-brown'
                }`}
              >
                <p className="font-label text-[10px] font-bold uppercase">R{r.round}</p>
                <p className="font-headline text-[16px] leading-tight tabular-nums">+{r.points}</p>
              </div>
            ))}
          </div>
        </section>
      )}

      {!result.isBot && rematch && (
        <section className="bg-light-card border-2 border-ink-brown ink-shadow-sm p-gutter-md flex flex-col gap-gutter-sm">
          <p className="font-label text-label-sm uppercase text-center text-muted-ink">REMATCH</p>
          {rematch.declined ? (
            <p className="font-label text-label-sm uppercase text-poster-red text-center">REMATCH DECLINED</p>
          ) : rematch.meAccepted && !rematch.rivalAccepted ? (
            <p className="font-label text-label-sm uppercase text-deep-teal text-center">
              WAITING FOR {opponent.handle}...
            </p>
          ) : rematch.rivalAccepted && !rematch.meAccepted ? (
            <div className="grid grid-cols-2 gap-gutter-sm">
              <button
                type="button"
                disabled={rematchBusy}
                onClick={() => onRematch('accept')}
                className="min-h-[48px] bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase disabled:opacity-50"
              >
                ACCEPT REMATCH
              </button>
              <button
                type="button"
                disabled={rematchBusy}
                onClick={() => onRematch('decline')}
                className="min-h-[48px] bg-cream text-ink-brown border-2 border-ink-brown font-label text-label-sm uppercase disabled:opacity-50"
              >
                DECLINE
              </button>
            </div>
          ) : (
            <button
              type="button"
              disabled={rematchBusy}
              onClick={() => onRematch('request')}
              className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase disabled:opacity-50"
            >
              {liveD.getText('result.rematchCta', DIALOGUES.result.rematchCta)}
            </button>
          )}
        </section>
      )}

      <div className="grid grid-cols-2 gap-gutter-sm">
        <Link
          to="/matchmaking"
          className="min-h-[48px] bg-deep-teal text-on-deep-teal border-2 border-ink-brown ink-shadow-sm font-label text-label-sm uppercase inline-flex items-center justify-center"
        >
          NEW MATCH
        </Link>
        <Link
          to="/"
          className="min-h-[48px] bg-light-card text-ink-brown border-2 border-ink-brown font-label text-label-sm uppercase inline-flex items-center justify-center"
        >
          HOME
        </Link>
      </div>

      <Link to={`/battle/${battleId}/result`} className="min-h-[48px] w-full bg-mustard text-on-mustard border-2 border-ink-brown ink-shadow-sm font-headline text-headline-sm uppercase inline-flex items-center justify-center">FULL REPORT &amp; SHARE CARD</Link>
    </div>
  );
}