import type { Translate } from "./presentation";
import { genreName, genreComment } from "./genres";
import { duration, type Summary, type Title } from "./summary";

type Scene =
	| "premiere"
	| "calendar"
	| "podium"
	| "episodes"
	| "marathon"
	| "pair"
	| "clock"
	| "months"
	| "versus"
	| "genres"
	| "credits"
	| "ticket";
export type Moment = {
	scene: Scene;
	label: string;
	value: string;
	note: string;
	title: Title;
	cast: Title[];
};

export function highlights(s: Summary, tr: Translate, locale: string) {
	const { first, last, marathonShow } = s;
	const lines: Moment[] = [];
	if (!first || !last) return lines;
	const year = first.date.getFullYear(),
		seed = year + s.count;
	const date = (day: string) =>
		new Date(day + "T12:00").toLocaleDateString(locale, {
			month: "long",
			day: "numeric",
		});
	const month = (i: number) =>
		new Date(year, i, 1).toLocaleDateString(locale, { month: "long" });
	const fmt = (n: number) =>
		n.toLocaleString(locale, { maximumFractionDigits: 2 });
	const pick = (...options: string[]) =>
		options[(seed + lines.length) % options.length];
	function add(
		scene: Scene,
		label: string,
		value: string,
		note: string,
		title: Title,
		cast: Title[] = [title],
	) {
		lines.push({ scene, label, value, note, title, cast });
	}
	const a = first.title,
		z = last.title;
	add(
		"premiere",
		pick(
			tr("Opening scene", "Primera escena"),
			tr("Where it started", "Así empezó todo"),
		),
		a.title,
		tr(
			`Your first entry of ${year} was on ${date(first.day)}.`,
			`El ${date(first.day)} estrenaste tu ${year} en pantalla.`,
		),
		a,
	);
	if (s.count === 1) return lines;
	const streak =
		s.streak >= 3
			? tr(
					`You kept a ${s.streak}-day streak going through ${date(s.streakEnd)}.`,
					`Encadenaste ${s.streak} días seguidos hasta el ${date(s.streakEnd)}.`,
				)
			: tr(
					`You logged ${s.count} entries this year.`,
					`Sumaste ${s.count} registros este año.`,
				);
	add(
		"calendar",
		tr("Your year in pixels", "Tu año en píxeles"),
		s.days.size === 1
			? tr("One active day", "Un día activo")
			: tr(`${s.days.size} active days`, `${s.days.size} días activos`),
		streak,
		s.days.get(s.streakEnd)![0].title,
	);
	const favorite = s.rated[0];
	if (favorite) {
		const ties = s.rated.filter((t) => t.rating === favorite.rating);
		add(
			"podium",
			ties.length > 1
				? tr("Tied for first", "Empate en cabeza")
				: pick(
						tr("Your highest rating", "Tu nota más alta"),
						tr("Top of your list", "En lo alto de tu lista"),
					),
			fmt(favorite.rating) + " / 10",
			ties.length === 1
				? tr(
						`${favorite.title} took the top spot on your list.`,
						`${favorite.title} se llevó tu mejor nota del año.`,
					)
				: ties
						.slice(0, 3)
						.map((t) => t.title)
						.join(" · ") + (ties.length > 3 ? " +" + (ties.length - 3) : ""),
			favorite,
			s.rated.slice(0, 3),
		);
	}
	const top = s.byEpisode[0];
	if (top?.episodes > 1) {
		const n = top.episodes,
			seasons = new Set(top.plays.map((p) => p.episode?.season)).size;
		const note =
			seasons > 1
				? tr(
						`You watched ${n} episodes across ${seasons} seasons.`,
						`Saltaste de temporada en temporada. Viste ${n} episodios de ${seasons} temporadas.`,
					)
				: tr(
						`You watched ${n} of your ${s.episodes} episodes here.`,
						`De los ${s.episodes} episodios del año, ${n} fueron de esta serie.`,
					);
		add(
			"episodes",
			pick(
				tr("Most episodes", "Más episodios"),
				tr("One more episode", "Un capítulo más"),
			),
			top.title,
			note,
			top,
		);
	}
	const best = s.months[s.peak];
	if (best < s.count) {
		const title = [...s.days.values()].find(
			(group) => group[0].date.getMonth() === s.peak,
		)![0].title;
		add(
			"months",
			tr("Peak month", "El mes más intenso"),
			month(s.peak),
			tr(
				`${best} of your ${s.count} entries came in a single month.`,
				`Concentraste ${best} de tus ${s.count} registros en un solo mes.`,
			),
			title,
		);
	}
	if (s.marathon > 1 && marathonShow) {
		const name = marathonShow.title;
		add(
			"marathon",
			tr("Biggest binge", "Maratón del año"),
			tr(`${s.marathon} episodes`, `${s.marathon} episodios`),
			pick(
				tr(
					`On ${date(s.marathonDay)}, one episode of ${name} turned into ${s.marathon}.`,
					`El ${date(s.marathonDay)} «uno más» acabó en ${s.marathon} episodios de ${name}.`,
				),
				tr(
					`${name} took over your screen on ${date(s.marathonDay)}.`,
					`El ${date(s.marathonDay)}, ${name} se adueñó de tu pantalla.`,
				),
			),
			marathonShow,
		);
	}
	const busy = s.days.get(s.busiest)!;
	const cast = [...new Map(busy.map((p) => [p.title.id, p.title])).values()];
	if (cast.length > 1) {
		add(
			"pair",
			tr("Busiest day", "Día más activo"),
			date(s.busiest),
			tr(
				`${busy.length} entries, ${cast.length} titles. From ${busy[0].title.title} to ${busy.at(-1)!.title.title}.`,
				`${busy.length} registros y ${cast.length} títulos. Empezaste con ${busy[0].title.title} y cerraste el día con ${busy.at(-1)!.title.title}.`,
			),
			cast[0],
			cast.slice(0, 3),
		);
	}
	const mostTime = s.byTime[0];
	if (mostTime && s.byTime.length > 1 && mostTime.plays.length > 1)
		add(
			"clock",
			tr("Most recorded time", "Más tiempo registrado"),
			duration(mostTime.minutes),
			tr(
				`${mostTime.title} accounted for ${Math.round((100 * mostTime.minutes) / s.minutes)}% of your known watch time.`,
				`${mostTime.title} se llevó el ${Math.round((100 * mostTime.minutes) / s.minutes)} % de tu tiempo con duración conocida.`,
			),
			mostTime,
		);
	const movies = s.movies
		.filter((t) => t.minutes)
		.sort((a, b) => b.minutes / b.plays.length - a.minutes / a.plays.length);
	if (movies.length > 1) {
		const longest = movies[0],
			shortest = movies.at(-1)!;
		const length = longest.minutes / longest.plays.length,
			short = shortest.minutes / shortest.plays.length;
		if (length > short)
			add(
				"ticket",
				tr("Longest movie", "La más larga"),
				longest.title,
				tr(
					`${duration(length)} on screen. That's ${duration(length - short)} longer than ${shortest.title}.`,
					`${duration(length)} de película. Duró ${duration(length - short)} más que ${shortest.title}.`,
				),
				longest,
			);
	}
	const double = [...s.days].find(
		([, plays]) =>
			new Set(
				plays.filter((p) => p.title.type === "movie").map((p) => p.title.id),
			).size >= 2,
	);
	if (double) {
		const films = [
			...new Map(
				double[1]
					.filter((p) => p.title.type === "movie")
					.map((p) => [p.title.id, p.title]),
			).values(),
		].slice(0, 2);
		const pair = s.movies.filter((t) => films.some((f) => f.id === t.id));
		const shared = pair[0].genres.find((key) => pair[1].genres.includes(key));
		const together = pair.every((t) => t.minutes)
			? duration(pair.reduce((sum, t) => sum + t.minutes / t.plays.length, 0))
			: "";
		const billing = shared
			? tr(
					`${genreName(shared, tr)} double feature`,
					`Sesión doble de ${genreName(shared, tr).toLocaleLowerCase(locale)}`,
				)
			: tr("Double feature", "Sesión doble");
		add(
			"pair",
			billing,
			date(double[0]),
			together
				? tr(
						`${films[0].title} and ${films[1].title} shared the bill. A total of ${together}.`,
						`${films[0].title} y ${films[1].title} compartieron cartel. Entre las dos sumaron ${together}.`,
					)
				: tr(
						`${films[0].title} and ${films[1].title} shared the bill.`,
						`Montaste tu propia sesión doble con ${films[0].title} y ${films[1].title}.`,
					),
			films[0],
			films,
		);
	}
	const rewatch = s.movies
		.filter((t) => t.plays.length > 1)
		.sort((a, b) => b.plays.length - a.plays.length)[0];
	if (rewatch)
		add(
			"ticket",
			tr("On repeat", "En bucle"),
			rewatch.title,
			tr(
				`You came back for a total of ${rewatch.plays.length} screenings.`,
				`Te sabías el final y volviste. La viste ${rewatch.plays.length} veces.`,
			),
			rewatch,
		);
	const old = s.movies
		.filter((t) => Number(t.release_date?.slice(0, 4)) >= 1888)
		.sort((a, b) => a.release_date!.localeCompare(b.release_date!))[0];
	if (old) {
		const then = Number(old.release_date!.slice(0, 4));
		if (year - then >= 10)
			add(
				"premiere",
				tr("Back in time", "Viaje en el tiempo"),
				String(then),
				tr(
					`You went back ${year - then} years with ${old.title}, your oldest movie.`,
					`Retrocediste ${year - then} años con ${old.title}, tu película más antigua.`,
				),
				old,
			);
	}
	const weekends = s.weekdays[0] + s.weekdays[6];
	if (s.count >= 10 && weekends > s.count / 2) {
		const weekend = [...s.days.values()].find(([p]) =>
			[0, 6].includes(p.date.getDay()),
		)!;
		add(
			"ticket",
			tr("Weekend screenings", "Sesiones de fin de semana"),
			Math.round((100 * weekends) / s.count) + "%",
			tr(
				`${weekends} of your entries were on Saturdays or Sundays.`,
				`El sofá tenía reserva para el fin de semana. Registraste ${weekends} visionados en sábado o domingo.`,
			),
			weekend[0].title,
		);
	}
	const gap = s.comparison.biggest;
	if (gap && gap.gap !== 0) {
		const name = gap.title.title;
		add(
			"versus",
			gap.gap > 0
				? tr("Your personal pick", "Tu apuesta personal")
				: tr("A tougher critic", "No te convenció tanto"),
			name,
			tr(
				`You gave it ${fmt(gap.title.rating)}. TMDB gave it ${fmt(gap.tmdb)}. Your biggest difference was ${fmt(Math.abs(gap.gap))} points.`,
				`Le diste un ${fmt(gap.title.rating)} frente al ${fmt(gap.tmdb)} de TMDB. Fue tu mayor diferencia del año.`,
			),
			gap.title,
		);
	}
	if (s.genres.length) {
		const [key, count] = s.genres[0];
		const titles = s.ranked.filter((t) => t.genres.includes(key));
		if (count >= 2)
			add(
				"genres",
				tr("Top genre", "Tu género más visto"),
				genreName(key, tr),
				genreComment(key, seed, tr) +
					" " +
					tr(
						`${count} titles, including ${titles[0].title}.`,
						`${count} títulos, entre ellos ${titles[0].title}.`,
					),
				titles[0],
				titles.slice(0, 3),
			);
	}
	const ending = pick(
		tr("Closing credits", "Créditos finales"),
		tr("Final scene", "Última escena"),
	);
	add(
		"credits",
		ending,
		z.title,
		a.id === z.id
			? tr(
					`You came full circle. Your first and last entries were both ${a.title}.`,
					`Círculo cerrado. Empezaste y terminaste con ${a.title}.`,
				)
			: tr(
					`From ${a.title} to your last entry on ${date(last.day)}. See you in the sequel.`,
					`De ${a.title} a tu último registro del ${date(last.day)}. Nos vemos en la secuela.`,
				),
		z,
		s.ranked.slice(0, 9),
	);
	return lines;
}
