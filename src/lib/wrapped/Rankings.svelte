<script lang="ts">
	import { resolve } from "$app/paths";
	import Cover from "./Cover.svelte";
	import {
		duration,
		topFive,
		type RankingMetric,
		type Summary,
	} from "./summary";
	import type { Translate } from "./presentation";

	let {
		summary: s,
		tr,
		locale,
	}: {
		summary: Summary;
		tr: Translate;
		locale: string;
	} = $props();

	const options = $derived([
		["rating", tr("Your ratings", "Tus notas"), s.rated.length],
		["episodes", tr("Episodes", "Episodios"), s.episodes],
		["minutes", tr("Time", "Tiempo"), s.minutes],
	] as const);
	let selected = $state<RankingMetric>();
	const metric = $derived(
		selected ??
			(s.rated.length ? "rating" : s.episodes ? "episodes" : "minutes"),
	);
	const rows = $derived(topFive(s, metric));
	const leaders = $derived(
		s.rated.filter((t) => t.rating === s.rated[0].rating).length,
	);
	const format = (n: number) =>
		n.toLocaleString(locale, { maximumFractionDigits: 2 });
</script>

<div class="heading">
	<h2>{tr("Your all-star cast", "Tu reparto estelar")}</h2>
	<div class="options" role="group" aria-label={tr("Rank by", "Ordenar por")}>
		{#each options as [id, label, total] (id)}
			<button
				class="plain"
				aria-pressed={metric === id}
				disabled={!total}
				onclick={() => (selected = id)}>{label}</button
			>
		{/each}
	</div>
</div>
<p aria-live="polite">
	{#if metric === "rating"}
		{#if leaders > 1}
			{leaders}
			{tr(
				"titles tied for first at",
				"títulos empatan en el primer puesto con un",
			)}
			{format(s.rated[0].rating)}.
		{/if}
		{tr("Your average was", "Tu media fue de")}
		{format(s.average)}/10
		{tr("across", "en")}
		{s.rated.length}
		{s.rated.length === 1
			? tr("rated title", "título puntuado")
			: tr("rated titles", "títulos puntuados")}.
		<a href="#ratings">{tr("Compare with TMDB", "Comparar con TMDB")} ↘</a>
	{:else if metric === "episodes"}
		{tr("Total episodes watched", "Total de episodios vistos")} · {s.episodes}
	{:else}
		{tr("Total watch time", "Tiempo total de visionado")} · {duration(
			s.minutes,
		)}
		{#if s.missing}
			· {tr(
				"Excludes unknown runtimes",
				"Se excluyen las duraciones desconocidas",
			)}{/if}
	{/if}
</p>
<ol>
	{#each rows as { title, rank } (title.id)}
		<li value={rank}>
			<a href={resolve(`/${title.type}/${title.tmdbId}`)}>
				<div class="poster">
					<Cover {title} lazy />
					<span class="badge">
						{#if metric === "rating"}★ {format(title.rating)}
						{:else if metric === "episodes"}{title.episodes} ep.
						{:else}{duration(title.minutes)}{/if}
					</span>
					<span class="rank"
						><strong>{String(rank).padStart(2, "0")}</strong></span
					>
				</div>
				<b>{title.title}</b>
				<small>
					{title.type === "movie"
						? tr("Movie", "Película")
						: title.episodes && metric !== "episodes"
							? title.episodes + " ep."
							: tr("Show", "Serie")}
					{#if metric === "minutes" && title.rating}
						· ★ {format(title.rating)}
					{:else if metric !== "minutes" && title.minutes}
						· {duration(title.minutes)}{/if}
				</small>
			</a>
		</li>
	{/each}
</ol>

<style>
	.heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 12px;
	}
	h2 {
		font-weight: 400;
		font-size: clamp(26px, 3.5vw, 42px);
		line-height: 1.15;
	}
	.options {
		display: flex;
		padding: 4px;
		border: 1px solid var(--bg-color-accent);
		background: var(--panel);
		border-radius: 30px;
	}
	.options button {
		padding: 11px 18px;
		border-radius: 24px;
		font-size: 14px;
		font-weight: 700;
	}
	button:disabled {
		opacity: 0.45;
		cursor: default;
	}
	button:enabled:hover {
		background: var(--accent-color);
	}
	.options button[aria-pressed="true"],
	.badge {
		color: #161616;
		background: var(--pop);
	}
	p,
	small {
		color: var(--text-color-accent);
	}
	p {
		font-size: 15px;
		margin: 14px 0 22px;
		line-height: 1.5;
	}
	p a {
		text-decoration: underline;
		text-underline-offset: 4px;
		font-weight: bold;
		margin-left: 4px;
	}
	:global(.theme-dark) p a {
		color: var(--pop);
	}
	ol {
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		gap: clamp(10px, 1.5vw, 20px);
		list-style: none;
	}
	li a {
		display: block;
	}
	.poster {
		position: relative;
		border-radius: 10px;
		overflow: hidden;
		container-type: inline-size;
	}
	a:is(:hover, :focus-visible) .poster {
		outline: 2px solid var(--pop);
	}
	.badge {
		position: absolute;
		top: 5%;
		left: 5%;
		padding: 6px 9px;
		border-radius: 6px;
		font-size: 14px;
		font-weight: bold;
	}
	.rank {
		position: absolute;
		inset: auto 0 0;
		padding: 22% 7% 6%;
		background: linear-gradient(transparent, #000c);
	}
	strong {
		display: block;
		transform: scaleX(0.68);
		transform-origin: left;
		color: white;
		font:
			1000 40cqw/1 "Arial Black",
			sans-serif;
		letter-spacing: -0.04em;
		text-shadow: 0 2px 12px #0005;
	}
	b {
		display: block;
		margin: 12px 0 5px;
		overflow-wrap: anywhere;
	}
	@media (max-width: 760px) {
		ol {
			grid-template-columns: none;
			grid-auto-flow: column;
			grid-auto-columns: min(44%, 190px);
			scroll-snap-type: x proximity;
			overflow-x: auto;
			padding: 3px 3px 10px;
			margin-inline: -3px;
		}
		li {
			scroll-snap-align: start;
		}
		.options {
			width: 100%;
		}
		.options button {
			flex: 1;
			padding: 10px 4px;
			font-size: 13px;
		}
	}
</style>
