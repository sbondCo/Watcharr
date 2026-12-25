import test from "node:test";
import assert from "node:assert/strict";
import { history, summarize, topFive } from "../src/lib/wrapped/summary.ts";
import {
	genreComment,
	genreKey,
	genreName,
	genreStats,
} from "../src/lib/wrapped/genres.ts";

const movie = {
	id: 1,
	status: "FINISHED",
	createdAt: "2026-03-01T10:00:00",
	content: { type: "movie", title: "A", runtime: 95 },
};
const tv = { ...movie, id: 2, content: { type: "tv", title: "B", runtime: 0 } };
const play = (customDate, countAsPlay = true) => ({
	type: "IMPORTED_ADDED_WATCHED",
	customDate,
	countAsPlay,
	createdAt: movie.createdAt,
});
const episode = (date, number = 1, status = "FINISHED") => ({
	type: "EPISODE_ADDED",
	customDate: date,
	createdAt: movie.createdAt,
	data: JSON.stringify({ season: 1, episode: number, status }),
});

test("use the original imported date, regardless of which action counted as a play", () => {
	for (const flag of [true, false]) {
		const years = history([
			{
				...movie,
				activity: [
					{
						type: "ADDED_WATCHED",
						createdAt: movie.createdAt,
						countAsPlay: flag,
					},
					play("2025-11-02T18:00:00", !flag),
					play("2025-11-08T19:00:00"),
				],
			},
		]);
		assert.equal(years.size, 1);
		const result = summarize(years.get(2025));
		assert.equal(result.movies.length, 1);
		assert.equal(result.moviePlays, 2);
		assert.equal(result.minutes, 190);
	}
});

test("in-progress shows, status changes, repeated episodes and duplicate timestamps", () => {
	const a = episode("2025-12-31T23:59:00"),
		b = episode("2026-01-01T00:01:00");
	const years = history([
		{
			...tv,
			status: "WATCHING",
			activity: [
				a,
				b,
				b,
				episode("2026-01-01T00:01:00", 2),
				{ ...episode("2026-01-01T01:00:00"), type: "EPISODE_STATUS_CHANGED" },
				episode("2026-01-02T10:00:00", 3, "WATCHING"),
				{ type: "EPISODE_ADDED", data: "invalid" },
				play("2026-01-04T10:00:00"),
			],
		},
	]);
	assert.equal(years.get(2025).length, 1);
	const result = summarize(years.get(2026), {
		2: { episodes: { "1/1": 44 }, genres: ["Drama", "Drama"] },
	});
	assert.equal(result.episodes, 3);
	assert.equal(result.days.size, 1);
	assert.equal(result.marathon, 3);
	assert.equal(result.minutes, 88);
	assert.equal(result.missing, 1);
	assert.deepEqual(result.genres, [["Drama", 1]]);
});

test("a show marked finished without episodes has no invented runtime", () => {
	const s = summarize(
		history([{ ...tv, content: { ...tv.content, runtime: 43 } }]).get(2026),
	);
	assert.equal(s.shows.length, 1);
	assert.equal(s.episodes, 0);
	assert.equal(s.minutes, 0);
	assert.equal(s.missing, 1);
});

test("ignore games, books, deleted entries, planned items and excluded completions", () => {
	assert.equal(
		history([
			{ ...movie, content: undefined, game: {} },
			{ ...movie, content: undefined, book: {} },
			{ ...movie, deletedAt: "2026-01-02" },
			{ ...movie, status: "PLANNED" },
			{
				...movie,
				activity: [
					{ type: "STATUS_CHANGED", data: "FINISHED", countAsPlay: false },
				],
			},
		]).size,
		0,
	);
	assert.equal(summarize([]).rated.length, 0);
});

test("streaks use calendar dates across DST and leap day, ratings ignore zero", () => {
	const activity = [
		"2024-02-28",
		"2024-02-29",
		"2024-03-01",
		"2024-03-30",
		"2024-03-31",
		"2024-04-01",
		"2024-04-02",
	].map((d) => play(d + "T17:00:00"));
	const s = summarize(
		history([
			{ ...movie, activity, rating: 8 },
			{ ...tv, activity: [episode("2024-03-31T23:30:00")], rating: 0 },
		]).get(2024),
	);
	assert.equal(s.streak, 4);
	assert.equal(s.streakEnd, "2024-04-02");
	assert.equal(s.peak, 2);
	assert.equal(s.busiest, "2024-03-31");
	assert.equal(s.average, 8);
	assert.equal(s.days.size, 7);
});

test("compare each rated title once, using the same sample for both averages", () => {
	const rated = (id, rating, vote_average) => ({
		...movie,
		id,
		rating,
		content: { ...movie.content, vote_average },
	});
	const years = history([
		{
			...rated(1, 9, 7.374),
			activity: [play("2026-02-01T10:00:00"), play("2026-02-02T10:00:00")],
		},
		rated(2, 6, 8.63),
		rated(3, 7, 7.001),
		rated(4, 10, 0),
		rated(5, 0, 9),
	]);
	const plays = years.get(2026);
	const c = summarize(plays).comparison;
	assert.equal(c.rows.length, 4);
	assert.deepEqual(
		c.rows.map((r) => r.gap),
		[undefined, 1.63, 0, -2.63],
	);
	assert.deepEqual([c.count, c.higher, c.lower, c.equal], [3, 1, 1, 1]);
	assert.equal(c.you, 22 / 3);
	assert.equal(c.tmdb, 23 / 3);
	assert.equal(c.biggest.title.id, 2);
	const enriched = summarize(plays, {
		4: { score: 8 },
		1: { score: 7.3 },
	}).comparison;
	assert.equal(enriched.count, 4);
	assert.equal(enriched.rows[0].gap, 2);
	assert.equal(enriched.rows[1].tmdb, 7.37);
});

test("no invented ratings or differences when TMDB scores are missing", () => {
	const c = summarize(history([{ ...tv, rating: 7 }]).get(2026)).comparison;
	assert.equal(c.count, 0);
	assert.equal(c.rows.length, 1);
	assert.equal(c.biggest, undefined);
	assert.equal(c.you, undefined);
	assert.equal(c.tmdb, undefined);
	assert.equal(summarize([]).comparison.rows.length, 0);
});

test("top five keeps shared ranks and skips unrated or unmeasured titles", () => {
	const rows = [9, 9, 9, 8, 8, 7, 0].map((rating, i) => ({
		...movie,
		id: i + 1,
		rating,
	}));
	const s = summarize(
		history([
			...rows,
			{ ...tv, id: 8, activity: [episode("2026-03-01T10:00:00")] },
			{
				...tv,
				id: 9,
				activity: [
					episode("2026-03-01T10:00:00"),
					episode("2026-03-01T11:00:00", 2),
				],
			},
		]).get(2026),
		{ 9: { runtime: 60 } },
	);
	assert.deepEqual(
		topFive(s, "rating").map((r) => r.rank),
		[1, 1, 1, 4, 4],
	);
	assert.deepEqual(
		topFive(s, "episodes").map((r) => r.title.id),
		[9, 8],
	);
	assert.deepEqual(
		topFive(s, "minutes").map((r) => r.rank),
		[1, 2, 2, 2, 2],
	);
	const unrated = summarize(history([tv]).get(2026));
	for (const metric of ["rating", "episodes", "minutes"]) {
		assert.deepEqual(topFive(unrated, metric), []);
	}
});

test("genre totals include rewatches in time but not title counts", () => {
	const years = history([
		{
			...movie,
			activity: [play("2026-03-02T18:00:00"), play("2026-04-04T19:00:00")],
		},
		{ ...tv, activity: [episode("2026-04-03T11:00:00")] },
	]);
	const result = summarize(years.get(2026), {
		1: { genres: ["27", "27", "18"] },
		2: { genres: ["18"], runtime: 44 },
	});
	assert.deepEqual(
		genreStats(result).map((g) => [g.key, g.count, g.minutes]),
		[
			["18", 2, 234],
			["27", 1, 190],
		],
	);
	assert.deepEqual(genreStats(summarize([])), []);
});

test("genre credits follow the language and genre, with a fallback for new tags", () => {
	const es = (_, text) => text,
		en = (text) => text;
	const key = genreKey("27", "Horror");
	assert.equal(genreName(key, es), "Terror");
	assert.equal(genreName(key, en), "Horror");
	assert.equal(genreName(genreKey("999", "Noir"), es), "Noir");
	assert.notEqual(genreComment(key, 1, es), genreComment(key, 2, es));
	assert.notEqual(genreComment(key, 1, es), genreComment("35", 1, es));
});
