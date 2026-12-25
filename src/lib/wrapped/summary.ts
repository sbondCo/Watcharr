import type { Activity, Watched } from "@/types";

// GET /watched (without pagination) returns entities, unlike the Media DTO on the home page.
export type HistoryItem = Pick<
	Watched,
	"id" | "rating" | "status" | "createdAt" | "activity"
> & {
	deletedAt?: string | null;
	content?: {
		type: "tv" | "movie";
		tmdbId: number;
		title: string;
		poster_path?: string;
		runtime?: number;
		vote_average?: number;
		release_date?: string;
	};
};
export type Title = NonNullable<HistoryItem["content"]> & {
	id: number;
	rating: number;
};
type Episode = { season: number; episode: number };
export type Play = {
	title: Title;
	date: Date;
	day: string;
	episode?: Episode;
};
export type Details = {
	genres?: string[];
	runtime?: number;
	score?: number;
	episodes?: Record<string, number>;
};
export type Metadata = Record<number, Details>;
const pad = (n: number) => String(n).padStart(2, "0");
export function dayKey(date: Date) {
	return [
		date.getFullYear(),
		pad(date.getMonth() + 1),
		pad(date.getDate()),
	].join("-");
}
function episodeFinished(a: Activity): Episode | undefined {
	if (a.type !== "EPISODE_ADDED" && a.type !== "EPISODE_STATUS_CHANGED") return;
	try {
		const { season, episode, status } = JSON.parse(a.data);
		if (
			status === "FINISHED" &&
			Number.isInteger(season) &&
			season >= 0 &&
			Number.isInteger(episode) &&
			episode > 0
		)
			return { season, episode };
	} catch {
		/* Ignore malformed activity from older imports. */
	}
}

export function history(rows: HistoryItem[]) {
	const years = new Map<number, Play[]>();
	for (const row of rows) {
		const c = row.content;
		if (row.deletedAt || !c || !(c.type === "movie" || c.type === "tv"))
			continue;
		const title: Title = {
			type: c.type,
			title: c.title,
			tmdbId: c.tmdbId,
			poster_path: c.poster_path,
			runtime: c.runtime,
			vote_average: c.vote_average,
			release_date: c.release_date,
			id: row.id,
			rating: row.rating || 0,
		};
		const seen = new Set<string>();
		const record = (stamp: string, episode?: Episode) => {
			const date = new Date(stamp);
			if (!Number.isFinite(date.getTime()) || date.getFullYear() < 1000) return;
			const key = [date.getTime(), episode?.season, episode?.episode].join("/");
			if (seen.has(key)) return;
			seen.add(key);
			const year = date.getFullYear();
			if (!years.has(year)) years.set(year, []);
			years.get(year)!.push({ date, day: dayKey(date), title, episode });
		};
		const actions = (row.activity || []).filter((a) => !a.deletedAt);
		if (c.type === "tv") {
			for (const a of actions) {
				const episode = episodeFinished(a);
				if (episode) record(a.customDate || a.createdAt, episode);
			}
			// A show-level play is not an extra episode or an extra viewing day.
			if (seen.size) continue;
		}
		// Importers may mark either the initial add OR the first imported date as
		// a play. Prefer the actual viewing dates, including subsequent rewatches.
		const imported = actions.filter(
			(a) => a.type === "IMPORTED_ADDED_WATCHED" && a.customDate,
		);
		for (const a of imported) record(a.customDate!);
		for (const a of actions) {
			if (!a.countAsPlay) continue;
			if (a.type === "ADDED_WATCHED" && imported.length) continue;
			record(a.customDate || a.createdAt);
		}
		// Older finished rows sometimes have no play flag. Respect an explicit
		// opt-out on status changes, and never use the date of a rating edit.
		if (
			!seen.size &&
			row.status === "FINISHED" &&
			!actions.some((a) => a.type === "STATUS_CHANGED")
		) {
			const add = actions.find((a) => a.type === "ADDED_WATCHED");
			record(add?.customDate || row.createdAt);
		}
	}
	for (const plays of years.values())
		plays.sort((a, b) => a.date.getTime() - b.date.getTime());
	return years;
}

// Compare the values shown in the UI, so a displayed tie never has a nonzero gap.
// Both averages use the exact same set of titles, regardless of rewatches.
function compareRatings(rated: Title[]) {
	const rows = rated.map((title) => {
		const score = title.vote_average;
		const tmdb =
			score && score > 0 && score <= 10
				? Math.round(score * 100) / 100
				: undefined;
		const gap =
			tmdb === undefined
				? undefined
				: Math.round((title.rating - tmdb) * 100) / 100;
		return { title, tmdb, gap };
	});
	const paired = rows.filter(
		(row): row is { title: Title; gap: number; tmdb: number } =>
			row.gap !== undefined && row.tmdb !== undefined,
	);
	const higher = paired.filter((row) => row.gap > 0).length;
	const lower = paired.filter((row) => row.gap < 0).length;
	return {
		rows,
		count: paired.length,
		higher,
		lower,
		equal: paired.length - higher - lower,
		you: paired.length
			? paired.reduce((sum, r) => sum + r.title.rating, 0) / paired.length
			: undefined,
		tmdb: paired.length
			? paired.reduce((sum, r) => sum + r.tmdb, 0) / paired.length
			: undefined,
		biggest: paired.sort((a, b) => Math.abs(b.gap) - Math.abs(a.gap)).at(0),
	};
}

export function summarize(plays: Play[], metadata: Metadata = {}) {
	const byTitle = new Map<
		number,
		Title & {
			plays: Play[];
			minutes: number;
			genres: string[];
			episodes: number;
		}
	>();
	const days = new Map<string, Play[]>();
	const months = Array.from({ length: 12 }, () => 0);
	const weekdays = Array.from({ length: 7 }, () => 0);
	let minutes = 0,
		episodes = 0,
		missing = 0,
		nights = 0,
		moviePlays = 0;
	for (const p of plays) {
		const { title: t, episode: e, date, day } = p;
		const info = metadata[t.id];
		if (!byTitle.has(t.id))
			byTitle.set(t.id, {
				...t,
				vote_average: t.vote_average || info?.score,
				plays: [],
				minutes: 0,
				episodes: 0,
				genres: info?.genres || [],
			});
		const entry = byTitle.get(t.id)!;
		entry.plays.push(p);
		if (!days.has(day)) days.set(day, []);
		days.get(day)!.push(p);
		months[date.getMonth()]++;
		weekdays[date.getDay()]++;
		if (date.getHours() >= 20) nights++;
		if (e) {
			episodes++;
			entry.episodes++;
		}
		if (t.type === "movie") moviePlays++;
		const length = e
			? info?.episodes?.[e.season + "/" + e.episode] ||
				t.runtime ||
				info?.runtime
			: t.type === "movie"
				? t.runtime || info?.runtime
				: 0;
		if (length && length > 0) {
			minutes += length;
			entry.minutes += length;
		} else missing++;
	}
	const titles = Array.from(byTitle.values());
	const movies = titles.filter((t) => t.type === "movie");
	const shows = titles.filter((t) => t.type === "tv");
	const rated = titles
		.filter((t) => t.rating > 0)
		.sort((a, b) => b.rating - a.rating);
	const ranked = [...titles].sort(
		(a, b) =>
			b.rating - a.rating ||
			b.plays.length - a.plays.length ||
			b.minutes - a.minutes,
	);
	const byTime = titles
		.filter((t) => t.minutes)
		.sort((a, b) => b.minutes - a.minutes);
	const byEpisode = shows
		.filter((t) => t.episodes)
		.sort((a, b) => b.episodes - a.episodes);
	const genres = new Map<string, number>();
	for (const t of titles)
		for (const genre of new Set(t.genres))
			genres.set(genre, (genres.get(genre) || 0) + 1);
	let streak = 0,
		run = 0,
		last = 0,
		streakEnd = "",
		busiest = "",
		marathon = 0,
		marathonShow: Title | undefined,
		marathonDay = "";
	for (const [key, list] of days) {
		// Date-only ISO strings use UTC. Local midnights can be 23 or 25 hours apart.
		const stamp = Date.parse(key);
		run = stamp - last === 86400000 ? run + 1 : 1;
		last = stamp;
		if (run > streak) {
			streak = run;
			streakEnd = key;
		}
		if (list.length > (days.get(busiest)?.length || 0)) busiest = key;
		const counts = new Map<number, number>();
		for (const p of list)
			if (p.episode) {
				const n = (counts.get(p.title.id) || 0) + 1;
				counts.set(p.title.id, n);
				if (n > marathon) {
					marathon = n;
					marathonShow = p.title;
					marathonDay = key;
				}
			}
	}
	const peak = months.indexOf(Math.max(...months));
	const weekday = weekdays.indexOf(Math.max(...weekdays));
	return {
		titles,
		movies,
		shows,
		episodes,
		moviePlays,
		minutes,
		missing,
		days,
		months,
		weekdays,
		peak,
		weekday,
		streak,
		streakEnd,
		busiest,
		nights,
		marathon,
		marathonShow,
		marathonDay,
		rated,
		comparison: compareRatings(rated),
		ranked,
		byTime,
		byEpisode,
		genres: [...genres].sort((a, b) => b[1] - a[1]),
		average: rated.length
			? rated.reduce((sum, t) => sum + t.rating, 0) / rated.length
			: 0,
		first: plays[0],
		last: plays.at(-1),
		count: plays.length,
	};
}
export type Summary = ReturnType<typeof summarize>;
export type RankingMetric = "rating" | "episodes" | "minutes";

export function topFive(s: Summary, metric: RankingMetric) {
	const titles = {
		rating: s.rated,
		episodes: s.byEpisode,
		minutes: s.byTime,
	}[metric];
	let rank = 0;
	return titles.slice(0, 5).map((title, i) => {
		if (!i || title[metric] !== titles[i - 1][metric]) rank = i + 1;
		return { title, rank };
	});
}

export function duration(minutes: number) {
	return (
		[
			minutes >= 60 ? Math.floor(minutes / 60) + " h" : "",
			minutes % 60 ? (minutes % 60) + " min" : "",
		]
			.filter(Boolean)
			.join(" ") || "—"
	);
}
