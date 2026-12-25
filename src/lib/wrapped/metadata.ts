import type { Media, TMDBSeasonDetails } from "@/types";
import { req } from "@/lib/util/api";
import { genreKey } from "./genres";
import type { Summary, Metadata } from "./summary";

// Only run on request. Limit concurrent calls and discard the results on navigation.
export async function loadDetails(
	summary: Summary,
	region: string | undefined,
	signal: AbortSignal,
	progress: (done: number, total: number) => void,
) {
	const result: Metadata = {};
	const jobs: Array<() => Promise<void>> = [];
	for (const t of summary.titles) {
		if (!(t.tmdbId > 0)) continue;
		const url = "/content/" + t.type + "/" + t.tmdbId;
		const info = (result[t.id] = { episodes: {} } as Metadata[number]);
		const options = () => ({
			signal: AbortSignal.any([signal, AbortSignal.timeout(15000)]),
		});
		jobs.push(async () => {
			const media = await req.get<Media>(url, {
				...options(),
				params: { region },
			});
			info.genres = media.genres
				?.map((g) => genreKey(g.id, g.name))
				.filter(Boolean);
			info.runtime = media.runtime;
			// Media DTO scores are out of 100. The watchlist stores scores out of 10.
			if (media.rating) info.score = media.rating / 10;
		});
		const seasons = new Set(
			t.plays.flatMap((p) => (p.episode ? [p.episode.season] : [])),
		);
		for (const season of seasons)
			jobs.push(async () => {
				// Passing watchedId here would change the user's last viewed season.
				const details = await req.get<TMDBSeasonDetails>(
					url + "/season/" + season,
					options(),
				);
				for (const e of details.episodes || [])
					if (e.runtime > 0)
						info.episodes![season + "/" + e.episode_number] = e.runtime;
			});
	}
	let cursor = 0,
		done = 0,
		failed = 0;
	const worker = async () => {
		while (!signal.aborted && cursor < jobs.length) {
			const job = jobs[cursor++];
			try {
				await job();
			} catch {
				failed++;
			}
			if (!signal.aborted) progress(++done, jobs.length);
		}
	};
	progress(0, jobs.length);
	await Promise.all([worker(), worker(), worker()]);
	return { result, failed };
}
