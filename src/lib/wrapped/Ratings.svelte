<script lang="ts">
	import { resolve } from "$app/paths";
	import type { Summary } from "./summary";
	import type { Translate } from "./presentation";
	import Cover from "./Cover.svelte";
	let {
		comparison: c,
		locale,
		tr,
	}: {
		comparison: Summary["comparison"];
		locale: string;
		tr: Translate;
	} = $props();
	let filter = $state("all"),
		order = $state("gap"),
		limit = $state(8);
	const number = $derived(
		new Intl.NumberFormat(locale, {
			minimumFractionDigits: 2,
			maximumFractionDigits: 2,
		}),
	);
	const signed = $derived(
		new Intl.NumberFormat(locale, {
			signDisplay: "exceptZero",
			minimumFractionDigits: 2,
			maximumFractionDigits: 2,
		}),
	);
	const fmt = (n: number | undefined) =>
		n === undefined ? "—" : number.format(n);
	const options = $derived([
		["all", tr("All", "Todas"), c.rows.length],
		["above", tr("Higher", "Por encima"), c.higher],
		["equal", tr("Same", "Iguales"), c.equal],
		["below", tr("Lower", "Por debajo"), c.lower],
		[
			"missing",
			tr("No TMDB score", "Sin nota de TMDB"),
			c.rows.length - c.count,
		],
	] as const);
	const rows = $derived.by(() => {
		const selected = c.rows.filter(({ gap }) => {
			switch (filter) {
				case "above":
					return gap !== undefined && gap > 0;
				case "below":
					return gap !== undefined && gap < 0;
				case "equal":
					return gap === 0;
				case "missing":
					return gap === undefined;
				default:
					return true;
			}
		});
		return selected.sort((a, b) => {
			if (order === "mine") return b.title.rating - a.title.rating;
			if (order === "tmdb") return (b.tmdb ?? -1) - (a.tmdb ?? -1);
			return (
				(b.gap === undefined ? -1 : Math.abs(b.gap)) -
				(a.gap === undefined ? -1 : Math.abs(a.gap))
			);
		});
	});
</script>

<div class="heading">
	<h2>{tr("Your ratings vs. TMDB", "Tus notas frente a TMDB")}</h2>
	<select aria-label={tr("Order ratings", "Ordenar notas")} bind:value={order}>
		<option value="gap">{tr("Biggest gap", "Mayor diferencia")}</option>
		<option value="mine">{tr("Your rating", "Tu nota")}</option>
		<option value="tmdb">TMDB</option>
	</select>
</div>
{#if c.count}
	<p>
		{tr(
			"Average across titles with both scores",
			"Media de títulos con ambas notas",
		)} ({c.count}) &nbsp;·&nbsp;
		<b>{tr("You", "Tú")} {fmt(c.you)}</b> &nbsp;·&nbsp;
		<b>TMDB {fmt(c.tmdb)}</b>
	</p>
{:else}
	<p>
		{tr(
			"No TMDB scores available for your rated titles.",
			"No hay notas de TMDB para los títulos que has valorado.",
		)}
	</p>
{/if}
<div class="filters">
	{#each options as [id, name, count] (id)}
		{#if count || filter === id}
			<button
				class="plain"
				aria-pressed={filter === id}
				onclick={() => {
					filter = id;
					limit = 8;
				}}>{name} · {count}</button
			>
		{/if}
	{/each}
</div>
<table>
	<thead
		><tr
			><th>{tr("Title", "Título")}</th><th>{tr("You", "Tú")}</th><th>TMDB</th
			><th>{tr("Gap", "Dif.")}</th></tr
		></thead
	>
	<tbody>
		{#each rows.slice(0, limit) as { title, tmdb, gap } (title.id)}
			<tr>
				<th scope="row"
					><a href={resolve(`/${title.type}/${title.tmdbId}`)}
						><div class="art"><Cover {title} lazy /></div>
						<span>{title.title}</span></a
					></th
				>
				<td>{fmt(title.rating)}</td>
				<td>{fmt(tmdb)}</td>
				<td
					><strong class:above={gap && gap > 0} class:below={gap && gap < 0}
						>{gap === undefined ? "—" : signed.format(gap)}</strong
					></td
				>
			</tr>
		{/each}
	</tbody>
</table>
{#if rows.length > limit}<button onclick={() => (limit += 16)}
		>{tr("Show more", "Ver más")}</button
	>{/if}

<style>
	.heading,
	.filters,
	a {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.heading,
	.filters {
		justify-content: space-between;
		flex-wrap: wrap;
	}
	h2 {
		font-weight: 400;
	}
	select,
	.filters button {
		font: inherit;
		font-size: 14px;
		padding: 8px 12px;
		border-radius: 6px;
		border: 1px solid var(--bg-color-accent);
		background: var(--bg-color);
		color: inherit;
	}
	p {
		margin-top: 10px;
		font-size: 14px;
		line-height: 1.6;
		color: var(--text-color-accent);
	}
	b {
		color: var(--text-color);
	}
	.filters {
		justify-content: start;
		margin: 18px 0 10px;
		gap: 6px;
	}
	.filters button:is(:hover, [aria-pressed="true"]) {
		background: var(--text-color);
		color: var(--bg-color);
	}
	table {
		font-size: 15px;
		width: 100%;
		border-collapse: collapse;
		font-variant-numeric: tabular-nums;
	}
	th,
	td {
		text-align: right;
		padding: 9px 10px;
		width: 14%;
		border-bottom: 1px solid var(--accent-color);
	}
	th:first-child {
		text-align: left;
		width: 58%;
	}
	thead {
		color: var(--text-color-accent);
		font-size: 13px;
	}
	table tbody tr th {
		background: transparent;
		border-radius: 0;
	}
	table tbody tr:nth-child(odd) th {
		background: var(--accent-color);
	}
	table tbody tr:hover :is(th, td) {
		background: var(--panel);
	}
	.art {
		flex: 0 0 32px;
		width: 32px;
	}
	a span {
		overflow-wrap: anywhere;
	}
	strong {
		display: inline-block;
		padding: 6px 9px;
		border-radius: 6px;
		background: var(--panel);
	}
	.above {
		background: color-mix(in srgb, #25b97e 22%, var(--bg-color));
	}
	.below {
		background: color-mix(in srgb, #ff6262 20%, var(--bg-color));
	}
	@media (max-width: 540px) {
		.art {
			display: none;
		}
		table,
		.filters button,
		thead {
			font-size: 12px;
		}
		th,
		td {
			padding: 10px 4px;
		}
		strong {
			padding: 6px 4px;
		}
		.filters button {
			padding: 7px;
		}
	}
</style>
