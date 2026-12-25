<script lang="ts">
	import { onDestroy, tick } from "svelte";
	import { store } from "@/store.svelte";
	import Icon from "@/lib/Icon.svelte";
	import Cover from "./Cover.svelte";
	import Activity from "./Activity.svelte";
	import Library from "./Library.svelte";
	import Genres from "./Genres.svelte";
	import Story from "./Story.svelte";
	import Ratings from "./Ratings.svelte";
	import Rankings from "./Rankings.svelte";
	import Export from "./Export.svelte";
	import { loadDetails } from "./metadata";
	import { highlights } from "./highlights";
	import { summarize, duration, type Metadata, type Play } from "./summary";
	import { metrics, themes, type Theme, type Translate } from "./presentation";
	let {
		plays,
		year,
		theme = $bindable(),
		tr,
		locale,
	}: {
		plays: Play[];
		year: number;
		theme: Theme;
		tr: Translate;
		locale: string;
	} = $props();
	let info = $state.raw<Metadata>({});
	const s = $derived(summarize(plays, info));
	const slides = $derived(highlights(s, tr, locale));
	// Keep the current story stable if TMDB finishes loading in the background.
	let story = $state.raw<ReturnType<typeof highlights>>([]);
	const posters = $derived(s.ranked.slice(0, 3));
	let storySummary = $state.raw<typeof s>();
	let autoplay = $state(false);
	let startX = 0,
		startY = 0;
	$effect(() => {
		if (panel !== "story" || !autoplay) return;
		const current = slide;
		const timer = setTimeout(() => {
			if (slide === current) next();
		}, 7500);
		return () => clearTimeout(timer);
	});
	let library: Library;
	let dialog: HTMLDialogElement;
	let panel = $state<"story" | "export" | "day">();
	let slide = $state(0),
		day = $state("");
	let progress = $state(""),
		failed = $state(0),
		loaded = $state(false);
	let controller: AbortController | undefined;
	onDestroy(() => controller?.abort());
	async function enrich() {
		const task = new AbortController();
		controller = task;
		const { result, failed: count } = await loadDetails(
			s,
			store.userSettings?.country,
			task.signal,
			(done, total) => (progress = done + " / " + total),
		);
		if (!task.signal.aborted) {
			info = result;
			failed = count;
			loaded = true;
		}
		progress = "";
	}
	async function open(mode: typeof panel) {
		if (mode === "story") {
			story = slides;
			storySummary = s;
			autoplay = false;
		}
		panel = mode;
		await tick();
		dialog.showModal();
	}
	function openDay(d: string) {
		day = d;
		open("day");
	}
	function next() {
		if (slide < story.length - 1) slide++;
		else panel = "export";
	}
	function keydown(e: KeyboardEvent) {
		if (panel !== "story" || !dialog.open) return;
		if (e.key === "ArrowRight") next();
		if (e.key === "ArrowLeft") slide = Math.max(0, slide - 1);
	}
</script>

<svelte:window onkeydown={keydown} />
<div
	class="wrapped"
	style:--pop={themes[theme].accent}
	style:--glow={themes[theme].glow}
	style:--base={themes[theme].background}
>
	<section class="hero">
		<div class="copy">
			<p>WATCHARR &nbsp; / &nbsp; {tr("YEAR IN REVIEW", "RESUMEN ANUAL")}</p>
			<h1>Wrapped<br /><em>{year}</em></h1>
			<div class="actions">
				<button
					class="plain primary"
					onclick={() => {
						slide = 0;
						open("story");
					}}
					><Icon i="play" wh={16} />{tr(
						"Play my Wrapped",
						"Ver mi Wrapped",
					)}</button
				>
				<button class="plain" onclick={() => open("export")}
					><Icon i="document" wh={17} />{tr(
						"Export image",
						"Exportar imagen",
					)}</button
				>
			</div>
		</div>
		<div class="posters" class:pair={posters.length === 2}>
			{#each posters as title, i (title.id)}
				<div class:front={!i} class:left={i === 1} class:right={i === 2}>
					<Cover {title} />
				</div>
			{/each}
			<span aria-hidden="true">✦</span><span aria-hidden="true">✧</span>
		</div>
		<div class="metrics">
			{#each metrics(s, tr) as [value, label] (label)}
				<div><b>{value}</b>{label}</div>
			{/each}
		</div>
	</section>
	<section class="details">
		<div>
			<h3>
				{s.missing
					? tr("Known watch time", "Tiempo con duración conocida")
					: tr("Estimated watch time", "Tiempo estimado")} · {duration(
					s.minutes,
				)}
			</h3>
			<p>
				{s.count - s.missing} / {s.count}
				{tr("entries with runtime", "registros con duración")}. {s.missing
					? tr(
							"Missing times are excluded.",
							"Se excluyen los tiempos desconocidos.",
						)
					: ""}
			</p>
			{#if loaded}
				{#if failed}<p>
						{failed}
						{failed === 1
							? tr("request failed", "consulta fallida")
							: tr("requests failed", "consultas fallidas")}
					</p>{/if}
			{:else}<p>
					{tr(
						"Optionally fetch genres and episode lengths via Watcharr’s TMDB connection.",
						"Puedes consultar géneros y duraciones de episodios mediante la conexión de Watcharr con TMDB.",
					)}
				</p>{/if}
		</div>
		{#if progress}
			<button onclick={() => controller?.abort()}
				>{tr("Cancel", "Cancelar")} · {progress}</button
			>
		{:else if !loaded || failed}
			<button onclick={enrich}
				>{failed
					? tr("Retry", "Reintentar")
					: tr("Complete with TMDB", "Completar con TMDB")}</button
			>
		{/if}
	</section>
	{#if s.rated.length || s.episodes || s.minutes}
		<section class="block">
			<Rankings summary={s} {tr} {locale} />
		</section>
	{/if}
	<section class="block">
		<Activity
			summary={s}
			{year}
			{locale}
			{tr}
			{openDay}
			openMonth={(n) => library.showMonth(n)}
		/>
	</section>
	{#if s.genres.length}
		<section class="block">
			<Genres summary={s} {tr} openGenre={(name) => library.showGenre(name)} />
		</section>
	{:else if loaded && !failed}
		<p>
			{tr(
				"No genres available for these titles.",
				"No hay géneros disponibles para estos títulos.",
			)}
		</p>
	{/if}
	<section class="block">
		<h2>{tr("Roll the credits", "Para los créditos")}</h2>
		<p>
			{s.moviePlays}
			{tr("movie plays", "sesiones de cine")} · {s.episodes}
			{tr("episodes", "episodios")}{#if s.rated.length}
				· {tr("Average rating", "Media de tus notas")}
				{s.average.toLocaleString(locale, { maximumFractionDigits: 2 })}/10 ({s
					.rated.length}){/if}
		</p>
		<div class="highlights">
			{#each slides as line, i (line.label)}
				<button
					class="plain moment"
					onclick={() => {
						slide = i;
						open("story");
					}}
				>
					<div><Cover title={line.title} lazy /></div>
					<span>{line.label}<b>{line.value}</b><small>{line.note}</small></span>
				</button>
			{/each}
		</div>
	</section>
	{#if s.rated.length}
		<section class="block" id="ratings">
			<Ratings comparison={s.comparison} {locale} {tr} />
		</section>
	{/if}
	<div class="block">
		<Library bind:this={library} summary={s} {locale} {tr} {year} />
	</div>
	<details>
		<summary>{tr("How this works", "Cómo se calcula")}</summary>
		<p>
			{tr(
				"Based on your current library and local viewing dates. Imported dates take priority. Movie replays count towards time, but titles count once. For shows without completed episode entries, a finished show counts as a title without adding episodes or minutes.",
				"Se usan tu biblioteca actual y las fechas locales, dando prioridad a las fechas importadas. Los revisionados suman tiempo y cada título cuenta una vez. Si una serie terminada no tiene episodios registrados, suma un título sin añadir episodios ni minutos.",
			)}
		</p>
		<p>
			{tr(
				"Ratings use your current scores on a 10-point scale. Time uses episode lengths when available, otherwise the saved runtime. Genre counts may overlap. Images are generated locally.",
				"Se usan las notas actuales sobre 10. El tiempo usa la duración del episodio si está disponible y, en su defecto, la duración guardada. Un título puede tener varios géneros. El PNG se genera localmente.",
			)}
		</p>
	</details>
	<dialog
		bind:this={dialog}
		onclose={() => (panel = undefined)}
		aria-label="Watcharr Wrapped"
	>
		<button
			class="plain close"
			aria-label={tr("Close", "Cerrar")}
			onclick={() => dialog.close()}><Icon i="close" wh={22} /></button
		>
		{#if panel === "export"}
			<Export summary={s} {year} {tr} bind:theme />
		{:else if panel === "story" && storySummary}
			{@const line = story[slide]}
			<div
				class="story"
				role="group"
				aria-label={tr("Year in review", "Resumen anual")}
				ontouchstart={(e) => {
					startX = e.touches[0].clientX;
					startY = e.touches[0].clientY;
				}}
				ontouchend={(e) => {
					const dx = e.changedTouches[0].clientX - startX,
						dy = e.changedTouches[0].clientY - startY;
					if (Math.abs(dx) > Math.max(55, Math.abs(dy) * 1.5)) {
						if (dx < 0) next();
						else slide = Math.max(0, slide - 1);
					}
				}}
			>
				<div class="tracks">
					{#each story as item, i (item.label)}<i class:on={i <= slide}
						></i>{/each}
				</div>
				{#key slide}
					<Story {line} summary={storySummary} {year} {locale} {tr} />
				{/key}
				<div class="actions">
					<button
						class="plain"
						disabled={slide === 0}
						aria-label={tr("Previous", "Anterior")}
						onclick={() => slide--}>←</button
					>
					<button
						class="plain auto"
						aria-pressed={autoplay}
						aria-label={autoplay
							? tr("Pause", "Pausar")
							: tr("Autoplay", "Reproducción automática")}
						onclick={() => (autoplay = !autoplay)}
						>{autoplay ? "Ⅱ" : "▶"} &nbsp;{slide + 1} / {story.length}</button
					>
					<button class="plain primary" onclick={next}
						>{slide === story.length - 1
							? tr("Export", "Exportar")
							: tr("Next", "Siguiente")} →</button
					>
				</div>
			</div>
		{:else if panel === "day"}
			<h2>
				{new Date(day + "T12:00").toLocaleDateString(locale, {
					dateStyle: "long",
				})}
			</h2>
			{#each s.days.get(day) || [] as play, i (i)}
				<div class="entry">
					<div><Cover title={play.title} /></div>
					<b>{play.title.title}</b>
					<span>
						{#if play.episode}
							{tr("S", "T")}{play.episode.season} E{play.episode.episode} ·
						{/if}
						{play.date.toLocaleTimeString(locale, {
							hour: "2-digit",
							minute: "2-digit",
						})}
					</span>
				</div>
			{/each}
		{/if}
	</dialog>
</div>

<style>
	.wrapped {
		--panel: color-mix(in srgb, var(--text-color) 6%, var(--bg-color));
	}
	h1,
	h2,
	h3 {
		font-weight: 400;
	}
	.hero,
	.story {
		color: white;
		background:
			radial-gradient(ellipse at 75% 37%, var(--glow), transparent 58%),
			var(--base);
	}
	.hero {
		border-radius: 18px;
		display: grid;
		grid-template-columns: 1fr 1fr;
		align-items: center;
		padding: 4.5% 5% 0;
		overflow: hidden;
	}
	.copy {
		position: relative;
		z-index: 1;
	}
	.copy p {
		font-size: 12px;
		font-weight: bold;
		letter-spacing: 2px;
		color: var(--pop);
		text-transform: uppercase;
	}
	h1 {
		font-size: clamp(50px, 8.2vw, 102px);
		letter-spacing: -0.045em;
		line-height: 1;
		margin: 24px 0;
	}
	em {
		font-style: normal;
		color: var(--pop);
		font-size: 1.13em;
	}
	.actions,
	.details,
	.moment,
	.entry,
	.tracks {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.actions {
		flex-wrap: wrap;
	}
	.actions button.plain {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 7px;
		fill: currentColor;
		padding: 12px 17px;
		border-radius: 7px;
		border: 1px solid #fff9;
		color: white;
		font-weight: 700;
		font-size: 14px;
	}
	.actions button.primary {
		color: #161616;
		background: var(--pop);
		border-color: var(--pop);
	}
	.actions button:enabled:hover {
		background: white;
		color: black;
	}
	button:disabled {
		opacity: 0.4;
		cursor: default;
	}
	.posters {
		position: relative;
		aspect-ratio: 1.36;
		display: grid;
		place-items: center;
		isolation: isolate;
	}
	.posters > div {
		width: 37%;
		position: absolute;
		filter: drop-shadow(0 10px 12px #0006);
		transform: rotate(-4deg);
	}
	.posters .front {
		z-index: 1;
		width: 42%;
	}
	.posters .left {
		transform: translate(-68%, 6%) rotate(-16deg);
	}
	.posters .right {
		transform: translate(68%, 6%) rotate(16deg);
	}
	.pair .front {
		transform: translate(31%, 0) rotate(7deg);
	}
	.pair .left {
		transform: translate(-38%, 3%) rotate(-12deg);
	}
	.posters > span {
		position: absolute;
		font-size: clamp(43px, 6vw, 86px);
		top: -5%;
		right: 10%;
		color: var(--pop);
		z-index: 2;
	}
	.posters > span:last-child {
		inset: auto auto 0 7%;
		transform: rotate(13deg);
	}
	.metrics {
		grid-column: 1/-1;
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		margin-top: 5%;
		border-top: 1px solid #fff4;
		padding: 25px 0;
	}
	.metrics div {
		text-align: center;
		font-size: 14px;
	}
	.metrics div + div {
		border-left: 1px solid #fff3;
	}
	.metrics b {
		display: block;
		color: var(--pop);
		font:
			400 clamp(27px, 4vw, 47px)/1.2 Shrikhand,
			sans-serif;
	}
	.details {
		background: var(--panel);
		border-radius: 10px;
		padding: 20px;
		margin-top: 16px;
		justify-content: space-between;
	}
	.details button {
		width: auto;
		flex-shrink: 0;
	}
	.details p,
	.block > p,
	details p {
		font-size: 14px;
		color: var(--text-color-accent);
		margin-top: 6px;
		line-height: 1.45;
	}
	.block,
	details {
		margin-top: 38px;
	}
	#ratings {
		scroll-margin-top: 100px;
	}
	.highlights {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(315px, 100%), 1fr));
		gap: 14px;
		margin-top: 18px;
	}
	button.moment {
		background: var(--panel);
		padding: 14px;
		border: 1px solid transparent;
		text-align: left;
		border-radius: 10px;
	}
	button.moment:hover {
		border-color: var(--text-color);
	}
	.moment div {
		flex: 0 0 24%;
		min-width: 0;
	}
	.moment span {
		color: var(--text-color-accent);
		overflow-wrap: anywhere;
	}
	.moment b {
		display: block;
		font:
			400 19px/1.2 Shrikhand,
			sans-serif;
		color: var(--text-color);
		margin: 7px 0;
	}
	.moment small {
		font-size: 13px;
	}
	summary {
		cursor: pointer;
	}
	dialog {
		margin: auto;
		position: fixed;
		background: var(--bg-color);
		color: var(--text-color);
		width: min(94%, 525px);
		max-height: 92dvh;
		border: 1px solid var(--bg-color-accent);
		border-radius: 12px;
		padding: 22px;
		overscroll-behavior: contain;
	}
	dialog::backdrop {
		background: #000c;
		backdrop-filter: blur(4px);
	}
	dialog > h2 {
		padding-right: 33px;
		margin-bottom: 12px;
	}
	button.close {
		position: absolute;
		right: 13px;
		top: 13px;
		background: #1a1a1a;
		color: white;
		fill: white;
		width: 32px;
		height: 32px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		z-index: 2;
	}
	.entry {
		border-top: 1px solid var(--bg-color-accent);
		padding: 9px 0;
		font-size: 14px;
	}
	.entry div {
		flex: 0 0 42px;
	}
	.entry b {
		flex: 1;
		overflow-wrap: anywhere;
	}
	.entry span {
		font-size: 12px;
		white-space: nowrap;
	}
	.story {
		margin: -22px;
		padding: 24px;
		text-align: center;
		background-position: center;
	}
	.tracks {
		gap: 4px;
		margin: 4px 38px 26px 0;
	}
	i {
		border-radius: 3px;
		flex: 1;
		height: 4px;
		background: #fff5;
	}
	i.on {
		background: var(--pop);
	}
	.story .actions {
		margin-top: 28px;
		justify-content: space-between;
	}
	.story {
		overflow: hidden;
		touch-action: pan-y;
	}
	.story .actions {
		gap: 4px;
		margin-top: 12px;
	}
	.story .actions button {
		padding: 10px 12px;
	}
	.story .actions .auto {
		border: 0;
	}
	@media (max-width: 760px) {
		.hero {
			display: flex;
			flex-direction: column;
			text-align: center;
			padding: 28px 14px 0;
		}
		.copy {
			display: contents;
		}
		h1 {
			font-size: clamp(46px, 14vw, 82px);
			margin: 17px 0 8px;
		}
		.posters {
			width: min(95%, 370px);
			margin-bottom: 20px;
		}
		.copy .actions {
			order: 1;
			justify-content: center;
			gap: 7px;
		}
		.actions button.plain {
			padding: 10px;
			font-size: 13px;
		}
		.metrics {
			order: 2;
			width: 100%;
			padding: 18px 0;
		}
		.metrics div {
			font-size: 12px;
		}
		.details {
			align-items: stretch;
			flex-direction: column;
			padding: 15px;
		}
	}
</style>
