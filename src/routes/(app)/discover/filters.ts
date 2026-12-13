import { DiscoverFilter, SearchType } from "@/types";

/**
 * Get the discover filters that are supported for a type.
 * Trending is supported by every type.
 */
export function getDiscoverFiltersForType(
	type: SearchType | undefined,
): DiscoverFilter[] {
	switch (type) {
		case SearchType.movie:
			return [
				DiscoverFilter.trending,
				DiscoverFilter.popular,
				DiscoverFilter.upcoming,
				DiscoverFilter.inTheatres,
			];
		case SearchType.show:
			return [
				DiscoverFilter.trending,
				DiscoverFilter.popular,
				DiscoverFilter.upcoming,
			];
		case SearchType.person:
			return [DiscoverFilter.trending, DiscoverFilter.popular];
		case SearchType.game:
			return [DiscoverFilter.trending, DiscoverFilter.upcoming];
		default:
			return [DiscoverFilter.trending];
	}
}

/**
 * Get the discover filter from the `filter` query param.
 * Falls back to trending if the param is missing, unknown,
 * or not supported for the type.
 */
export function parseDiscoverFilter(
	param: string | null,
	type: SearchType | undefined,
): DiscoverFilter {
	const supported = getDiscoverFiltersForType(type);
	const f = supported.find((s) => s === param);
	return f ?? DiscoverFilter.trending;
}
