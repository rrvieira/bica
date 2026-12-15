/* eslint-disable */
/* tslint:disable */
// @ts-nocheck
/*
 * ---------------------------------------------------------------
 * ## THIS FILE WAS GENERATED VIA SWAGGER-TYPESCRIPT-API        ##
 * ##                                                           ##
 * ## AUTHOR: acacode                                           ##
 * ## SOURCE: https://github.com/acacode/swagger-typescript-api ##
 * ---------------------------------------------------------------
 */

export type MediaType = "image" | "video";

/** An item of a section, of the type its `type` names. */
export type Item =
  | ({
      type: "article";
    } & Article)
  | ({
      type: "cover";
    } & Cover)
  | ({
      type: "reddit_post";
    } & RedditPost)
  | ({
      type: "tweet";
    } & Tweet)
  | ({
      type: "instagram_post";
    } & InstagramPost)
  | ({
      type: "instagram_stories";
    } & InstagramStories)
  | ({
      type: "match";
    } & Match);

/** A section, as populators send it. */
export interface SectionInput {
  /**
   * The section's heading, e.g. "Reddit".
   * @maxLength 100
   */
  title: string;
  /**
   * Where the section goes on the page: lowest first, then by key.
   * @default 0
   */
  order?: number;
  /**
   * A few words above the items, e.g. what stands out today. Plain text.
   * @maxLength 5000
   */
  summary?: string;
  /**
   * The items, in the order they show, possibly none. Consecutive covers show as a row of front pages, consecutive instagram_stories as Instagram's row of stories, and consecutive matches as one panel of games.
   * @maxItems 300
   */
  items: Item[];
}

/** A news article: the first of a section with an image leads, its image above it. */
export interface Article {
  type: "article";
  /**
   * The few words above the title: a topic, a club, a place.
   * @maxLength 100
   */
  kicker?: string;
  /** @maxLength 500 */
  title: string;
  /**
   * The lead, or a summary. Plain text.
   * @maxLength 5000
   */
  summary?: string;
  /**
   * Longer text, shown on demand. Markdown.
   * @maxLength 40000
   */
  body?: string;
  /** An image or a video, which Bica fetches and keeps. */
  image?: Media;
  /**
   * The newspaper or site, e.g. "Público".
   * @maxLength 100
   */
  source?: string;
  /** @maxLength 100 */
  author?: string;
  /** The article's page. */
  url?: WebURL;
  /** @format date-time */
  publishedAt?: string;
  /**
   * The site sells it to its subscribers: its page may ask for a login, or show only its start. Marked with a padlock.
   * @default false
   */
  forSubscribers?: boolean;
  /**
   * Only its start came, the rest being for the site's subscribers: its summary and body are of that start. Marked as forSubscribers is, and said at the end of its body.
   * @default false
   */
  cut?: boolean;
}

/** A newspaper's front page of the day. */
export interface Cover {
  type: "cover";
  /**
   * The newspaper, e.g. "Record".
   * @maxLength 100
   */
  source: string;
  /** An image, not a video. */
  image: Media;
  /** The newspaper's site, or the page of the cover. */
  url?: WebURL;
}

/** A Reddit post, shown as Reddit does, with the comments chosen. */
export interface RedditPost {
  type: "reddit_post";
  /**
   * Without "r/", e.g. "portugal".
   * @maxLength 100
   */
  subreddit: string;
  /** The address of an image or a video: an http:// or https:// one, which Bica fetches (JPEG, PNG, GIF, WebP, AVIF, MP4, WebM or QuickTime, up to 500 MB), or the `url` POST /api/media answered for a file sent to it. Once kept, it is `/api/media/{name}`. */
  subredditIcon?: FileURL;
  /**
   * The user's name, without "u/".
   * @maxLength 100
   */
  author?: string;
  /** @maxLength 500 */
  title: string;
  /** @maxLength 100 */
  flair?: string;
  /**
   * The post's text. Markdown.
   * @maxLength 40000
   */
  text?: string;
  /**
   * Its images, a gallery when several, or its video.
   * @maxItems 20
   */
  media?: Media[];
  /** What a link post links to. */
  link?: Link;
  /** The post's page on Reddit. */
  url?: WebURL;
  /**
   * Upvotes less downvotes.
   * @default 0
   */
  score?: number;
  /**
   * How many comments it has, of which only those chosen are in comments.
   * @min 0
   * @default 0
   */
  commentCount?: number;
  /** @format date-time */
  createdAt?: string;
  /** The comments chosen, as threads: at most 500 in all, and 9 levels of replies. */
  comments?: Comment[];
}

/** A Reddit comment, with the replies chosen. */
export interface Comment {
  /**
   * Without "u/". The post's author's comments are marked OP.
   * @maxLength 100
   */
  author: string;
  /**
   * Markdown.
   * @maxLength 40000
   */
  text: string;
  /** @default 0 */
  score?: number;
  /** @format date-time */
  createdAt?: string;
  replies?: Comment[];
}

/** A post on X, shown as X does. It needs text, media, a link or a quoted tweet. */
export interface Tweet {
  type: "tweet";
  /** Who posted on X or Instagram. */
  author: Account;
  /**
   * Who reposted it, shown above it as "… reposted".
   * @maxLength 100
   */
  repostedBy?: string;
  /**
   * The handle of the account it replies to, without "@".
   * @maxLength 100
   */
  replyTo?: string;
  /**
   * Plain text: @handles, #hashtags and addresses become links.
   * @maxLength 40000
   */
  text?: string;
  /**
   * Laid out as X does: one alone, two side by side, three with the first tall, four in a grid.
   * @maxItems 4
   */
  media?: Media[];
  /** The card of a link it shares. */
  link?: Link;
  /** The tweet a tweet quotes, in a box under it. It needs text or media. */
  quoted?: QuotedTweet;
  /** The tweet's page on X. */
  url?: WebURL;
  /** @format date-time */
  createdAt?: string;
  /** @min 0 */
  replies?: number;
  /** @min 0 */
  reposts?: number;
  /** @min 0 */
  likes?: number;
  /** @min 0 */
  views?: number;
}

/** The tweet a tweet quotes, in a box under it. It needs text or media. */
export interface QuotedTweet {
  /** Who posted on X or Instagram. */
  author: Account;
  /**
   * Plain text: @handles, #hashtags and addresses become links.
   * @maxLength 40000
   */
  text?: string;
  /** @maxItems 4 */
  media?: Media[];
  /** The tweet's page on X. */
  url?: WebURL;
  /** @format date-time */
  createdAt?: string;
}

/** An Instagram post, shown as Instagram does: a carousel when it has several media, cropped to between 4:5 and 1.91:1 as the first is. */
export interface InstagramPost {
  type: "instagram_post";
  /** Who posted on X or Instagram. */
  author: Account;
  /** @maxLength 500 */
  location?: string;
  /**
   * @maxItems 20
   * @minItems 1
   */
  media: Media[];
  /**
   * Plain text: @handles, #hashtags and addresses become links.
   * @maxLength 40000
   */
  caption?: string;
  /** The post's page on Instagram. */
  url?: WebURL;
  /** @min 0 */
  likes?: number;
  /** @min 0 */
  commentCount?: number;
  /** @format date-time */
  createdAt?: string;
}

/** An Instagram account's stories, which play one after the other, full screen, as on Instagram. */
export interface InstagramStories {
  type: "instagram_stories";
  /** Who posted on X or Instagram. */
  author: Account;
  /**
   * @maxItems 100
   * @minItems 1
   */
  stories: Story[];
}

export interface Story {
  /** An image shows for 5 seconds, a video as long as it lasts. */
  media: Media;
  /** @format date-time */
  createdAt?: string;
}

/** A football game: one to come, with its kick-off, channels, odds and the teams' places and form, or one played, with its score, scorers, and xG and xGOT where known. Consecutive matches show as one panel: those to come under Today, then those played under Results, each grouped by competition and stage in the order sent. Its row opens its url. */
export interface Match {
  type: "match";
  /** To come (`scheduled`), played (`finished`), or not to be played when planned. Only a finished game has scores, goals, penalties, an aggregate, extra time, xG and xGOT, and it needs both scores. */
  status: "scheduled" | "finished" | "postponed" | "cancelled";
  /**
   * When it starts, or started. Shown as the time of day, with the weekday when not of the digest's day.
   * @format date-time
   */
  kickoff: string;
  /** What a game is of. */
  competition: Competition;
  /** The home team, shown first. */
  home: MatchSide;
  /** The away team. */
  away: MatchSide;
  /**
   * It went to extra time.
   * @default false
   */
  extraTime?: boolean;
  /**
   * The channels showing it, e.g. "SportTV 1".
   * @maxItems 5
   */
  tv?: string[];
  /** A bookmaker's decimal odds on the result after 90 minutes. */
  odds?: Odds;
  /** The game's page, which the panel opens from the score, or the time. */
  url?: WebURL;
}

/** What a game is of. */
export interface Competition {
  /**
   * The competition, e.g. "Liga Portugal", "UEFA Champions League".
   * @maxLength 100
   */
  name: string;
  /**
   * Its round or stage, e.g. "Jornada 14", "Fase de Liga · Jornada 7", "Oitavos-de-Final · 2.ª mão".
   * @maxLength 100
   */
  stage?: string;
}

/** A team in a game. */
export interface MatchSide {
  /**
   * e.g. "FC Porto".
   * @maxLength 100
   */
  name: string;
  /** Its crest, an image shown small: one with a transparent background suits the light page and the dark. */
  crest?: FileURL;
  /** Its page, which the panel opens from its name and crest. */
  url?: WebURL;
  /**
   * Its place in the competition's table (a league's, a league phase's, a group's), for a game to come. Left out where there is none: a knockout round, a friendly.
   * @min 1
   */
  position?: number;
  /**
   * Its latest results, oldest first. The page shows the last five, the latest on the right.
   * @maxItems 10
   */
  form?: ("win" | "draw" | "loss")[];
  /**
   * Its goals in a finished game, extra time's included, a shoot-out's not.
   * @min 0
   */
  score?: number;
  /**
   * Its penalties scored in a shoot-out: given for both teams, or neither.
   * @min 0
   */
  penalties?: number;
  /**
   * Its goals over both legs of a tie, on the second leg: given for both teams, or neither.
   * @min 0
   */
  aggregate?: number;
  /**
   * The goals it was given, in the order scored. An own goal is listed under the team it counted for.
   * @maxItems 30
   */
  goals?: Goal[];
  /**
   * Its expected goals (xG) in a finished game, e.g. 2.41: given for both teams, or neither. Shown with two decimals, as a bar of each team's share.
   * @format double
   * @min 0
   * @max 20
   */
  xg?: number;
  /**
   * Its expected goals on target (xGOT) in a finished game, e.g. 2.88: given for both teams, or neither. Shown as `xg` is.
   * @format double
   * @min 0
   * @max 20
   */
  xgot?: number;
}

/** A goal, shown as "Samu 85’", a player's goals together: "Victor Froholdt 39’, 48’". */
export interface Goal {
  /**
   * Who scored it; for an own goal, the player of the other team.
   * @maxLength 100
   */
  player: string;
  /**
   * The minute: 45 for 45+2’.
   * @min 1
   * @max 130
   */
  minute: number;
  /**
   * How far into added time: 2 for 45+2’.
   * @min 0
   * @max 30
   */
  addedTime?: number;
  /**
   * A penalty is marked "(pen)", an own goal "(og)".
   * @default "goal"
   */
  kind?: "goal" | "penalty" | "ownGoal";
}

/** A bookmaker's decimal odds on the result after 90 minutes. */
export interface Odds {
  /**
   * On the home team winning, e.g. 1.44.
   * @format double
   * @exclusiveMin 1
   */
  home: number;
  /**
   * On a draw.
   * @format double
   * @exclusiveMin 1
   */
  draw: number;
  /**
   * On the away team winning.
   * @format double
   * @exclusiveMin 1
   */
  away: number;
  /**
   * Whose odds they are, e.g. "Betano".
   * @maxLength 100
   */
  bookmaker?: string;
}

/** Who posted on X or Instagram. */
export interface Account {
  /**
   * Without "@".
   * @maxLength 100
   */
  handle: string;
  /**
   * The display name.
   * @maxLength 100
   */
  name?: string;
  /** The address of an image or a video: an http:// or https:// one, which Bica fetches (JPEG, PNG, GIF, WebP, AVIF, MP4, WebM or QuickTime, up to 500 MB), or the `url` POST /api/media answered for a file sent to it. Once kept, it is `/api/media/{name}`. */
  avatar?: FileURL;
  /** @default false */
  verified?: boolean;
}

/** A link, with its preview. */
export interface Link {
  /** An http:// or https:// address. */
  url: WebURL;
  /** @maxLength 500 */
  title?: string;
  /** @maxLength 5000 */
  description?: string;
  /** The address of an image or a video: an http:// or https:// one, which Bica fetches (JPEG, PNG, GIF, WebP, AVIF, MP4, WebM or QuickTime, up to 500 MB), or the `url` POST /api/media answered for a file sent to it. Once kept, it is `/api/media/{name}`. */
  image?: FileURL;
}

/** An image or a video, which Bica fetches and keeps. */
export interface Media {
  /** Left out, the file tells. Bica always fills it in. */
  type?: MediaType;
  /** The address of an image or a video: an http:// or https:// one, which Bica fetches (JPEG, PNG, GIF, WebP, AVIF, MP4, WebM or QuickTime, up to 500 MB), or the `url` POST /api/media answered for a file sent to it. Once kept, it is `/api/media/{name}`. */
  url: FileURL;
  /** The image a video shows before it plays. */
  poster?: FileURL;
  /**
   * What it shows, for who can't see it.
   * @maxLength 5000
   */
  alt?: string;
  /**
   * In pixels, with height: the page keeps its room while it loads. Bica finds those of JPEG, PNG and GIF images itself.
   * @min 0
   */
  width?: number;
  /** @min 0 */
  height?: number;
}

/** The address of an image or a video: an http:// or https:// one, which Bica fetches (JPEG, PNG, GIF, WebP, AVIF, MP4, WebM or QuickTime, up to 500 MB), or the `url` POST /api/media answered for a file sent to it. Once kept, it is `/api/media/{name}`. */
export type FileURL = string;

/**
 * An http:// or https:// address.
 * @format uri
 */
export type WebURL = string;

/** A section, as kept: its files are Bica's copies. */
export interface Section {
  /** @format date */
  date: string;
  key: string;
  title: string;
  order: number;
  summary?: string;
  /**
   * When it was last sent.
   * @format date-time
   */
  updatedAt: string;
  items: Item[];
}

export interface PutResult {
  /** A section, as kept: its files are Bica's copies. */
  section: Section;
  /** Why each file that couldn't be fetched wasn't, by the JSON path of its address, which stays the populator's. */
  warnings?: Record<string, string>;
}

export interface Digest {
  /** @format date */
  date: string;
  /** By order, then by key. */
  sections: Section[];
}

export interface Days {
  /**
   * Bica's today.
   * @format date
   */
  today: string;
  /** Latest first. */
  days: Day[];
}

/** A day that has a digest, and its sections, without their items. */
export interface Day {
  /** @format date */
  date: string;
  /**
   * When its last section arrived.
   * @format date-time
   */
  updatedAt: string;
  sections: DaySection[];
}

/** A section of a day, without its items. */
export interface DaySection {
  key: string;
  title: string;
  /** How many items it has. */
  items: number;
}

export interface SearchResults {
  /** How many items were found in all. */
  total: number;
  /** Those asked for, after `offset`. */
  results: SearchResult[];
}

export interface SearchResult {
  /**
   * The day of the digest it is in.
   * @format date
   */
  date: string;
  /** The key of its section. */
  section: string;
  sectionTitle: string;
  /** Its place among the section's items, from 0. */
  item: number;
  type: "article" | "reddit_post" | "tweet" | "instagram_post" | "match";
  /** Where it is from: the paper, `@account`, `r/subreddit`, or a game's competition. */
  source: string;
  /** An article's, a Reddit post's or a game's title, whole, with the words found marked; empty for the others. A game's is its teams, with the score once played: "FC Ribeira 2–0 Atlético da Serra". */
  title: Excerpt;
  /** Some words around those found in its text, or in its comments, or its text's start for a post found by its source; empty when only its title or source has them. */
  excerpt: Excerpt;
  /** Whether the excerpt is of its comments: its title and text don't have the words. */
  inComments: boolean;
}

/** A text in parts, those found marked. An ellipsis (…) starts or ends it where its text goes on. */
export type Excerpt = Fragment[];

export interface Fragment {
  text: string;
  /**
   * Whether it is one of the words found.
   * @default false
   */
  match?: boolean;
}

export interface Status {
  /**
   * Bica's today.
   * @format date
   */
  today: string;
  /**
   * The latest day with a digest, if any.
   * @format date
   */
  latest?: string;
  /**
   * The oldest day kept, if any.
   * @format date
   */
  oldest?: string;
  /** How many days are kept. */
  days: number;
  retentionDays: number;
  /** The files kept, and the largest Bica takes. */
  media: MediaUsage;
}

/** The files kept, and the largest Bica takes. */
export interface MediaUsage {
  files: number;
  /** @format int64 */
  bytes: number;
  /**
   * The largest file Bica takes, in bytes, fetched or sent to POST /api/media: a populator choosing among a video's sizes takes one under it.
   * @format int64
   */
  maxFileSize: number;
}

/** A file kept. */
export interface File {
  /** Where it is served, for a section to show it. */
  url: string;
  type: MediaType;
  /**
   * In bytes.
   * @format int64
   */
  size: number;
  /** Of JPEG, PNG and GIF images. */
  width?: number;
  height?: number;
}

export interface Settings {
  /**
   * How many days of digests are kept, today's included, with their files: 0 keeps them all.
   * @min 0
   * @max 3650
   * @default 90
   */
  retentionDays: number;
}

export interface Error {
  /** What went wrong. */
  error: string;
}

export interface Problems {
  error: string;
  /** What is missing or invalid, by the JSON path of each field, e.g. `items[3].author.handle`. */
  problems: Record<string, string>;
}
