import type { Translate } from "./presentation";
import type { Summary } from "./summary";

// Use the stable TMDB ID even when Watcharr serves names in another language.
const names: Record<string, [string, string]> = {
	28: ["Action", "Acción"],
	12: ["Adventure", "Aventura"],
	16: ["Animation", "Animación"],
	35: ["Comedy", "Comedia"],
	80: ["Crime", "Crimen"],
	99: ["Documentary", "Documental"],
	18: ["Drama", "Drama"],
	10751: ["Family", "Familia"],
	14: ["Fantasy", "Fantasía"],
	36: ["History", "Historia"],
	27: ["Horror", "Terror"],
	10402: ["Music", "Música"],
	9648: ["Mystery", "Misterio"],
	10749: ["Romance", "Romance"],
	878: ["Science fiction", "Ciencia ficción"],
	10770: ["TV movie", "Película de TV"],
	53: ["Thriller", "Suspense"],
	10752: ["War", "Bélica"],
	37: ["Western", "Wéstern"],
	10759: ["Action & Adventure", "Acción y aventura"],
	10762: ["Kids", "Infantil"],
	10763: ["News", "Noticias"],
	10764: ["Reality", "Reality"],
	10765: ["Sci-Fi & Fantasy", "Ciencia ficción y fantasía"],
	10766: ["Soap", "Telenovela"],
	10767: ["Talk", "Entrevistas"],
	10768: ["War & Politics", "Guerra y política"],
};
export function genreKey(id: string, name: string) {
	return Object.hasOwn(names, id) ? id : name;
}
export function genreName(key: string, tr: Translate) {
	return Object.hasOwn(names, key) ? tr(...names[key]) : key;
}

export function genreComment(key: string, seed: number, tr: Translate) {
	const pick = (a: string, b: string) => (seed % 2 ? a : b);
	switch (key) {
		case "27":
			return pick(
				tr("You went back into the basement.", "Volviste a bajar al sótano."),
				tr(
					"You kept the lights on for the credits.",
					"Mejor dejar la luz encendida hasta los créditos.",
				),
			);
		case "9648":
		case "80":
		case "53":
			return pick(
				tr("Everyone was a suspect.", "Aquí hasta el narrador era sospechoso."),
				tr(
					"You stayed for the twist.",
					"Viniste por el misterio y te quedaste por el giro final.",
				),
			);
		case "878":
		case "14":
		case "10765":
			return pick(
				tr(
					"One universe wasn't enough.",
					"Un solo universo se te quedó pequeño.",
				),
				tr(
					"Your passport is full of imaginary places.",
					"Tu pasaporte está lleno de mundos imaginarios.",
				),
			);
		case "35":
			return pick(
				tr(
					"You stayed for the punchline.",
					"Esperaste hasta el último chiste.",
				),
				tr(
					"Your year could use a laugh track.",
					"A tu año solo le faltan las risas enlatadas.",
				),
			);
		case "18":
			return pick(
				tr("Pass the tissues.", "Que alguien pase los pañuelos."),
				tr(
					"You gave the close-ups time to breathe.",
					"Lo tuyo fueron las miradas que lo dicen todo.",
				),
			);
		case "10749":
			return pick(
				tr("You were rooting for that kiss.", "Estabas esperando ese beso."),
				tr(
					"There was always room for one more meet-cute.",
					"Siempre cabía un flechazo más.",
				),
			);
		case "28":
		case "12":
		case "10759":
			return pick(
				tr(
					"You gave the stunt crew a busy year.",
					"Los especialistas no tuvieron descanso.",
				),
				tr(
					"You took the scenic route at full speed.",
					"Elegiste la ruta con más persecuciones.",
				),
			);
		case "99":
		case "36":
			return tr(
				"Based on a true story. Often.",
				"Eso de «basado en hechos reales» te va.",
			);
		case "16":
			return tr(
				"A year drawn frame by frame.",
				"Un año dibujado fotograma a fotograma.",
			);
		default:
			return pick(
				tr("A recurring theme in your year.", "El hilo conductor de tu año."),
				tr(
					"This one kept coming back.",
					"Siempre acababas volviendo a este género.",
				),
			);
	}
}
export function genreStats(s: Summary) {
	return s.genres.map(([key, count]) => {
		const titles = s.ranked.filter((t) => t.genres.includes(key));
		return {
			key,
			count,
			titles,
			minutes: titles.reduce((sum, t) => sum + t.minutes, 0),
		};
	});
}
