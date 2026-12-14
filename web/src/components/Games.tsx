import type { ReactNode } from 'react'
import type { Match, MatchSide, Odds } from '../api'
import { formatGoals, formatKickoff, ordinal } from '../format'

/** A game, with the id of its place among its section's items, at which a
 *  search's result opens it. */
export interface PlacedGame {
  game: Match
  id: string
}

interface GamesProps {
  games: PlacedGame[]
  /** The digest's day: a game on another shows its weekday. */
  date: string
  /** The id of the item a search's result opens, if any. */
  found?: string
}

/** The games of a section, in one panel: those to come under Today, then
 *  those played under Results, each grouped by competition and stage in the
 *  order sent. */
export function Games({ games, date, found }: GamesProps) {
  const coming = games.filter((g) => g.game.status !== 'finished')
  const played = games.filter((g) => g.game.status === 'finished')
  return (
    <section className="games" aria-label="Games">
      {coming.length > 0 && <GameBlock title="Today" games={coming} date={date} found={found} />}
      {played.length > 0 && <GameBlock title="Results" games={played} date={date} found={found} />}
    </section>
  )
}

/** Consecutive games of a competition and stage. */
interface Competition {
  name: string
  stage?: string
  games: PlacedGame[]
}

function byCompetition(games: PlacedGame[]): Competition[] {
  const groups: Competition[] = []
  for (const g of games) {
    const last = groups[groups.length - 1]
    const { name, stage } = g.game.competition
    if (last && last.name === name && last.stage === stage) last.games.push(g)
    else groups.push({ name, stage, games: [g] })
  }
  return groups
}

function GameBlock({ title, games, date, found }: GamesProps & { title: string }) {
  return (
    <div className="games-block">
      <h3 className="games-title">{title}</h3>
      {byCompetition(games).map((c, i) => (
        <div className="games-competition" key={i}>
          <p className="games-competition-name">
            <span>{c.name}</span>
            {c.stage && <span className="games-stage">{c.stage}</span>}
          </p>
          {c.games.map(({ game, id }) =>
            game.status === 'finished' ? (
              <Result key={id} game={game} id={id} found={found === id} />
            ) : (
              <Fixture key={id} game={game} date={date} id={id} found={found === id} />
            ),
          )}
        </div>
      ))}
    </div>
  )
}

/** A game's row, which opens its page when it has one. */
function Row({ className, url, id, found, children }: { className: string; url?: string; id: string; found: boolean; children: ReactNode }) {
  const cls = `game ${className}${found ? ' found' : ''}`
  return url ? (
    <a className={cls} href={url} target="_blank" rel="noreferrer" id={id}>
      {children}
    </a>
  ) : (
    <div className={cls} id={id}>
      {children}
    </div>
  )
}

/** A game to come: when, on which channels, the teams with their places
 *  and form, and the odds. */
function Fixture({ game: g, date, id, found }: { game: Match; date: string; id: string; found: boolean }) {
  const off = g.status === 'postponed' ? 'Postponed' : g.status === 'cancelled' ? 'Cancelled' : undefined
  // Both teams keep room for a place when either has one, so that their
  // forms line up.
  const places = g.home.position !== undefined || g.away.position !== undefined
  return (
    <Row className="game-fixture" url={g.url} id={id} found={found}>
      <div className="game-when">
        {off ? <span className="game-off">{off}</span> : <span className="game-time">{formatKickoff(g.kickoff, date)}</span>}
        {!off && g.tv && g.tv.length > 0 && <span className="game-tv">{g.tv.join(' · ')}</span>}
      </div>
      <div className="game-teams">
        <Team side={g.home} places={places} />
        <Team side={g.away} places={places} />
      </div>
      {!off && g.odds && <GameOdds odds={g.odds} />}
    </Row>
  )
}

function Team({ side, places }: { side: MatchSide; places: boolean }) {
  return (
    <div className="game-team">
      <Crest side={side} />
      <span className="game-name">{side.name}</span>
      {places && (
        <span className="game-position" title={side.position ? 'Place in the table' : undefined}>
          {side.position ? ordinal(side.position) : ''}
        </span>
      )}
      {side.form && side.form.length > 0 && <Form form={side.form.slice(-5)} />}
    </div>
  )
}

const formLetter = { win: 'W', draw: 'D', loss: 'L' } as const
const formWord = { win: 'Win', draw: 'Draw', loss: 'Loss' } as const

/** The latest results, oldest first. */
function Form({ form }: { form: NonNullable<MatchSide['form']> }) {
  return (
    <span className="game-form" role="img" aria-label={`Form, oldest first: ${form.map((f) => formWord[f]).join(', ')}`}>
      {form.map((f, i) => (
        <span key={i} className={`game-form-${f}`} aria-hidden>
          {formLetter[f]}
        </span>
      ))}
    </span>
  )
}

function GameOdds({ odds }: { odds: Odds }) {
  const prices = [
    ['1', odds.home],
    ['X', odds.draw],
    ['2', odds.away],
  ] as const
  return (
    <div className="game-odds">
      <div className="game-prices">
        {prices.map(([label, price]) => (
          <span key={label} className="game-price">
            <span>{label}</span>
            {price.toFixed(2)}
          </span>
        ))}
      </div>
      {odds.bookmaker && <span className="game-bookmaker">{odds.bookmaker}</span>}
    </div>
  )
}

/** A game played: each team's score and who scored, the winner in bold. */
function Result({ game: g, id, found }: { game: Match; id: string; found: boolean }) {
  const winner = winnerOf(g)
  const pens = g.home.penalties !== undefined && g.away.penalties !== undefined
  const note = resultNote(g)
  return (
    <Row className="game-result" url={g.url} id={id} found={found}>
      <span className="game-status">{pens ? 'Pens' : g.extraTime ? 'AET' : 'FT'}</span>
      <div className="game-sides">
        <Side side={g.home} won={winner === g.home} lost={winner === g.away} />
        <Side side={g.away} won={winner === g.away} lost={winner === g.home} />
        {note && <p className="game-note">{note}</p>}
      </div>
    </Row>
  )
}

function Side({ side, won, lost }: { side: MatchSide; won: boolean; lost: boolean }) {
  const scorers = formatGoals(side.goals ?? [])
  return (
    <div className={`game-side${won ? ' won' : ''}${lost ? ' lost' : ''}`}>
      <Crest side={side} />
      <span className="game-name">{side.name}</span>
      <span className="game-score">{side.score}</span>
      {scorers && <span className="game-scorers">{scorers}</span>}
    </div>
  )
}

/** The team that won the game: by its score, or by its shoot-out. */
function winnerOf({ home, away }: Match): MatchSide | undefined {
  const by = (h?: number, a?: number) => (h === undefined || a === undefined || h === a ? undefined : h > a ? home : away)
  return by(home.score, away.score) ?? by(home.penalties, away.penalties)
}

/** What the score doesn't tell: extra time, the aggregate of a tie, a
 *  shoot-out. */
function resultNote({ home, away, extraTime }: Match): string {
  const parts: string[] = []
  if (extraTime) parts.push('After extra time')
  const tell = (what: string, h?: number, a?: number) => {
    if (h === undefined || a === undefined) return
    if (h === a) parts.push(`${what} ${h}–${a}`)
    else parts.push(`${h > a ? home.name : away.name} win ${Math.max(h, a)}–${Math.min(h, a)} on ${what.toLowerCase()}`)
  }
  tell('Aggregate', home.aggregate, away.aggregate)
  tell('Penalties', home.penalties, away.penalties)
  return parts.join(' · ')
}

function Crest({ side }: { side: MatchSide }) {
  return side.crest ? (
    <img className="game-crest" src={side.crest} alt="" width={22} height={22} loading="lazy" decoding="async" />
  ) : (
    <span className="game-crest game-crest-none" aria-hidden />
  )
}
