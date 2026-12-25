import { baseURL } from "@/lib/util/api";
import type { Summary, Title } from "./summary";

export const themes = {
	Watcharr: { background: "#171512", accent: "#f8da79", glow: "#965823" },
	Neon: { background: "#10101a", accent: "#c1fc42", glow: "#6232c4" },
	Ocean: { background: "#051c32", accent: "#8af5df", glow: "#126ab7" },
	Sunset: { background: "#300f22", accent: "#ffd09c", glow: "#d63655" },
};
export type Theme = keyof typeof themes;
export function posterUrl(t: Title) {
	return t.poster_path ? baseURL + "/img" + t.poster_path : "";
}
export type Translate = (en: string, es: string) => string;
export function metrics(s: Summary, tr: Translate) {
	return [
		[s.movies.length, tr("Movies", "Películas")],
		[s.shows.length, tr("Shows", "Series")],
		[s.episodes, tr("Episodes", "Episodios")],
		[s.days.size, tr("Active days", "Días activos")],
	] as const;
}
