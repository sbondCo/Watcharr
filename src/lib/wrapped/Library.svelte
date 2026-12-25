<script lang="ts">
	import { genreName } from "./genres";
	import type { Summary } from "./summary";
	import { duration } from "./summary";
	import type { Translate } from "./presentation";
	import Cover from "./Cover.svelte";
	import { resolve } from "$app/paths";
	let {
		summary: s,
		tr,
		locale,
		year,
	}: {
		summary: Summary;
		tr: Translate;
		locale: string;
		year: number;
	} = $props();
	let query = $state(""),
		type = $state(""),
		genre = $state(""),
		month = $state(-1),
		order = $state("rating"),
		limit = $state(18);
	let section: HTMLElement;
	export function showGenre(name: string) {
		showMonth(-1);
		genre = name;
	}
	export function showMonth(n: number) {
		query = type = genre = "";
		month = n;
		limit = 18;
		section.scrollIntoView();
	}
	const list = $derived.by(() => {
		const q = query.trim().toLowerCase();
		const filtered = s.titles.filter(
			(t) =>
				(!type || t.type === type) &&
				(!genre || t.genres.includes(genre)) &&
				t.title.toLowerCase().includes(q) &&
				(month < 0 || t.plays.some((p) => p.date.getMonth() === month)),
		);
		return filtered.sort((a, b) => {
			switch (order) {
				case "rating":
					return b.rating - a.rating || b.plays.length - a.plays.length;
				case "time":
					return b.minutes - a.minutes;
				case "episodes":
					return b.episodes - a.episodes;
				default:
					return (
						b.plays.at(-1)!.date.getTime() - a.plays.at(-1)!.date.getTime()
					);
			}
		});
	});
</script>

<section bind:this={section}>
	<h2>{tr("Your library", "Tu biblioteca")} · {list.length}</h2>
	<div class="filters">
		<input
			type="search"
			placeholder={tr("Find a title", "Buscar título")}
			aria-label={tr("Search library", "Buscar en biblioteca")}
			bind:value={query}
		/>
		<select aria-label={tr("Type", "Tipo")} bind:value={type}
			><option value="">{tr("All titles", "Todo")}</option><option value="movie"
				>{tr("Movies", "Películas")}</option
			><option value="tv">{tr("Shows", "Series")}</option></select
		>
		<select aria-label={tr("Month", "Mes")} bind:value={month}
			><option value={-1}>{tr("All months", "Todos los meses")}</option>
			{#each s.months as count, i (i)}{#if count}<option value={i}
						>{new Date(year, i, 1).toLocaleString(locale, {
							month: "long",
						})}</option
					>{/if}{/each}
		</select>
		{#if s.genres.length}<select
				aria-label={tr("Genre", "Género")}
				bind:value={genre}
				><option value="">{tr("All genres", "Todos los géneros")}</option>
				{#each s.genres as [name, n] (name)}<option value={name}
						>{genreName(name, tr)} ({n})</option
					>{/each}</select
			>{/if}
		<select aria-label={tr("Sort by", "Ordenar por")} bind:value={order}>
			<option value="rating">{tr("Top rated", "Mejor nota")}</option><option
				value="episodes">{tr("Most episodes", "Más episodios")}</option
			>
			<option value="time">{tr("Most time", "Más tiempo")}</option><option
				value="date">{tr("Most recent", "Más recientes")}</option
			></select
		>
	</div>
	{#if month >= 0}<p>
			{tr(
				"Titles from this month, with annual totals.",
				"Títulos de este mes con totales anuales.",
			)}
		</p>{/if}
	{#if !list.length}<p>{tr("No matches", "Sin resultados")}</p>{/if}
	<div class="grid">
		{#each list.slice(0, limit) as t (t.id)}
			<a href={resolve(`/${t.type}/${t.tmdbId}`)} title={t.title}>
				<Cover title={t} lazy />
				{#if t.rating}<span>★ {t.rating}/10</span>{/if}
				<b>{t.title}</b>
				<small
					>{t.type === "tv"
						? t.episodes
							? t.episodes + " ep."
							: tr("Show", "Serie")
						: tr("Movie", "Película")}{t.minutes
						? " · " + duration(t.minutes)
						: ""}</small
				>
			</a>
		{/each}
	</div>
	{#if list.length > limit}<button onclick={() => (limit += 18)}
			>{tr("Show more", "Ver más")}</button
		>{/if}
</section>

<style>
	section {
		scroll-margin-top: 100px;
	}
	h2 {
		font-weight: 400;
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin: 15px 0;
	}
	input {
		flex: 1;
		min-width: 170px;
	}
	select {
		max-width: 100%;
		padding: 8px;
		border: 1px solid var(--bg-color-accent);
		background: var(--bg-color);
		color: inherit;
		border-radius: 6px;
		flex: auto;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(150px, 30%), 1fr));
		gap: 22px 12px;
		margin: 18px 0;
	}
	a {
		position: relative;
		min-width: 0;
		transition: transform 0.2s;
	}
	a:hover {
		transform: translateY(-4px);
	}
	a span {
		position: absolute;
		top: 7px;
		left: 7px;
		padding: 4px 7px;
		border-radius: 5px;
		background: #151515e6;
		font-weight: bold;
		color: var(--pop);
		font-size: 13px;
	}
	b {
		display: block;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		margin-top: 8px;
	}
	small,
	p {
		color: var(--text-color-accent);
	}
	@media (max-width: 500px) {
		.grid {
			gap: 15px 8px;
		}
		b {
			font-size: 13px;
		}
		small {
			font-size: 11px;
		}
	}
</style>
