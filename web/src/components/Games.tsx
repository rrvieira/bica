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

/** A game's row. Its teams and its centre are links, each to its page,
 *  when it has one: the row itself isn't. */
function Row({ className, id, found, children }: { className: string; id: string; found: boolean; children: ReactNode }) {
  return (
    <div className={`game ${className}${found ? ' found' : ''}`} id={id}>
      {children}
    </div>
  )
}

/** A link to a page of the game's, in a new tab, or the same without one. */
function MaybeLink({ className, url, children }: { className: string; url?: string; children: ReactNode }) {
  return url ? (
    <a className={className} href={url} target="_blank" rel="noreferrer">
      {children}
    </a>
  ) : (
    <div className={className}>{children}</div>
  )
}

/** The game's line, as a scoreboard: the home team, what goes between them,
 *  which opens the game's page, the away team. */
function Line({ game, home, away, children }: { game: Match; home: ReactNode; away: ReactNode; children: ReactNode }) {
  return (
    <div className="game-line">
      {home}
      <MaybeLink className="game-centre" url={game.url}>
        {children}
      </MaybeLink>
      {away}
    </div>
  )
}

/** A team, its crest towards the centre, which opens the team's page. */
function Club({ side, home, won }: { side: MatchSide; home?: boolean; won?: boolean }) {
  return (
    <MaybeLink className={`game-club${home ? ' game-club-home' : ''}${won ? ' won' : ''}`} url={side.url}>
      {home && <span className="game-name">{side.name}</span>}
      <Crest side={side} />
      {!home && <span className="game-name">{side.name}</span>}
    </MaybeLink>
  )
}

/** A game to come: when and on which channels between the teams, each
 *  team's place and form under it, and the odds. */
function Fixture({ game: g, date, id, found }: { game: Match; date: string; id: string; found: boolean }) {
  const off = g.status === 'postponed' ? 'Postponed' : g.status === 'cancelled' ? 'Cancelled' : undefined
  const standing = [g.home, g.away].some((s) => s.position !== undefined || (s.form?.length ?? 0) > 0)
  return (
    <Row className="game-fixture" id={id} found={found}>
      <Line game={g} home={<Club side={g.home} home />} away={<Club side={g.away} />}>
        {off ? <span className="game-off">{off}</span> : <span className="game-time">{formatKickoff(g.kickoff, date)}</span>}
        {!off && g.tv && g.tv.length > 0 && (
          <span className="game-sub game-tv">
            {g.tv.map((c) => (
              <span key={c}>{c}</span>
            ))}
          </span>
        )}
      </Line>
      {standing && (
        <div className="game-under">
          <Standing side={g.home} home />
          <Standing side={g.away} />
        </div>
      )}
      {!off && g.odds && <GameOdds odds={g.odds} home={g.home.name} away={g.away.name} />}
    </Row>
  )
}

/** A team's place and form, the form towards the centre. */
function Standing({ side, home }: { side: MatchSide; home?: boolean }) {
  const place = side.position !== undefined && (
    <span className="game-position" title="Place in the table">
      {ordinal(side.position)}
    </span>
  )
  const form = side.form && side.form.length > 0 && <Form form={side.form.slice(-5)} />
  return (
    <div className={`game-standing${home ? ' game-standing-home' : ''}`}>
      {home ? place : form}
      {home ? form : place}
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

/** The odds as one quiet line: home, draw, away, the draw's under the time. */
function GameOdds({ odds, home, away }: { odds: Odds; home: string; away: string }) {
  const at = odds.bookmaker ? ` at ${odds.bookmaker}` : ''
  const price = (p: number) => <span className="game-price">{p.toFixed(2)}</span>
  return (
    <p className="game-odds" title={`${home} ${odds.home.toFixed(2)}, draw ${odds.draw.toFixed(2)}, ${away} ${odds.away.toFixed(2)}${at}`}>
      <span className="game-odds-home">Odds {price(odds.home)} ·</span>
      {price(odds.draw)}
      <span className="game-odds-away">
        · {price(odds.away)}
        {at}
      </span>
    </p>
  )
}

/** A game played: the score between the teams, the winner in bold, who
 *  scored under each, and its xG and xGOT where known. */
function Result({ game: g, id, found }: { game: Match; id: string; found: boolean }) {
  const winner = winnerOf(g)
  const pens = g.home.penalties !== undefined && g.away.penalties !== undefined
  const note = resultNote(g)
  const home = formatGoals(g.home.goals ?? [])
  const away = formatGoals(g.away.goals ?? [])
  return (
    <Row className="game-result" id={id} found={found}>
      <Line game={g} home={<Club side={g.home} home won={winner === g.home} />} away={<Club side={g.away} won={winner === g.away} />}>
        <span className="game-score">
          <span>{g.home.score}</span>
          <span className="game-dash">–</span>
          <span>{g.away.score}</span>
        </span>
        <span className="game-sub game-status">{pens ? 'Pens' : g.extraTime ? 'AET' : 'FT'}</span>
      </Line>
      {(home.length > 0 || away.length > 0) && (
        <div className="game-under game-goals">
          <Scorers lines={home} team={g.home.name} home />
          <Scorers lines={away} team={g.away.name} />
        </div>
      )}
      {note && <p className="game-note">{note}</p>}
      <Expected game={g} />
    </Row>
  )
}

/** The game's xG and xGOT, each given for both teams or neither. */
function Expected({ game: g }: { game: Match }) {
  const stats = [
    { name: 'xG', title: 'Expected goals', home: g.home.xg, away: g.away.xg },
    { name: 'xGOT', title: 'Expected goals on target', home: g.home.xgot, away: g.away.xgot },
  ].filter((s) => s.home !== undefined && s.away !== undefined)
  if (stats.length === 0) return null
  return (
    <div className="game-stats">
      {stats.map((s) => (
        <Stat key={s.name} {...s} home={s.home!} away={s.away!} homeName={g.home.name} awayName={g.away.name} />
      ))}
    </div>
  )
}

/** A number of both teams: each team's at its side, its name between them,
 *  and under them a bar of each team's share, the larger in the accent. */
function Stat({ name, title, home, away, homeName, awayName }: { name: string; title: string; home: number; away: number; homeName: string; awayName: string }) {
  const total = home + away
  const lead = (v: number, other: number) => (total > 0 && v >= other ? ' lead' : '')
  // Percentages: grow factors that add up to under 1, as 0.00 and 0.48 do,
  // would leave part of the bar empty.
  const share = (v: number) => (total > 0 ? (100 * v) / total : 50)
  return (
    <div className="game-stat" title={`${title}: ${homeName} ${home.toFixed(2)}, ${awayName} ${away.toFixed(2)}`}>
      <p className="game-stat-line">
        <span className="game-stat-value">{home.toFixed(2)}</span>
        <span>{name}</span>
        <span className="game-stat-value">{away.toFixed(2)}</span>
      </p>
      {/* Two zeros share the bar evenly, neither leading. */}
      <span className="game-stat-bar" aria-hidden>
        <span className={`game-stat-share${lead(home, away)}`} style={{ flexGrow: share(home) }} />
        <span className={`game-stat-share${lead(away, home)}`} style={{ flexGrow: share(away) }} />
      </span>
    </div>
  )
}

function Scorers({ lines, team, home }: { lines: string[]; team: string; home?: boolean }) {
  return (
    <ul className={`game-scorers${home ? ' game-scorers-home' : ''}`} aria-label={lines.length > 0 ? `${team}’s goals` : undefined}>
      {lines.map((l) => (
        <li key={l}>{l}</li>
      ))}
    </ul>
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
