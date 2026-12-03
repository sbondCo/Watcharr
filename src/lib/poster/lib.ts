import type { Media, SupportedMedia, Watched, WatchedStatus } from "@/types";

export type PosterExtraDetails = {
	rating: number | undefined;
	status: WatchedStatus | undefined;
	dateAdded?: string;
	dateModified?: string;
	/**
	 * Only for shows.
	 */
	lastWatched?: string;

	media: Media;
};

export function buildExtraDetails(
	t: SupportedMedia | undefined,
	w: Watched,
	m: Media,
): PosterExtraDetails {
	const obj = {
		rating: w.rating,
		status: w.status,
		dateAdded: w.createdAt,
		dateModified: w.updatedAt,
		lastWatched: w.watchingSeason,
		media: m,
	} as PosterExtraDetails;
	return obj;
}
