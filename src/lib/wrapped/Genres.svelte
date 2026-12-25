<script lang="ts">
	import { duration, type Summary } from "./summary";
	import { genreStats, genreComment, genreName } from "./genres";
	import type { Translate } from "./presentation";
	import Cover from "./Cover.svelte";
	let {
		summary: s,
		tr,
		openGenre,
	}: {
		summary: Summary;
		tr: Translate;
		openGenre: (key: string) => void;
	} = $props();
	let timed = $state(false),
		expanded = $state(false);
	const stats = $derived(genreStats(s));
	const rows = $derived(
		timed ? [...stats].sort((a, b) => b.minutes - a.minutes) : stats,
	);
	const first = $derived(rows[0]);
	const covered = $derived(s.titles.filter((t) => t.genres.length).length);
</script>

<div class="genres">
	<div class="lead">
		<div class="covers">
			{#each first.titles.slice(0, 3) as title (title.id)}<div>
					<Cover {title} lazy />
				</div>{/each}
		</div>
		<small
			>{timed
				? tr("Most watch time", "Más tiempo de pantalla")
				: tr("Most titles", "Más títulos")}</small
		>
		<h2>{genreName(first.key, tr)}</h2>
		<p>{genreComment(first.key, s.count + s.first.date.getFullYear(), tr)}</p>
	</div>
	<div>
		<div class="switch">
			<h2>{tr("Genres", "Géneros")}</h2>
			{#if stats.some((g) => g.minutes)}
				<button
					class="plain"
					aria-pressed={!timed}
					onclick={() => (timed = false)}>{tr("Titles", "Títulos")}</button
				>
				<button
					class="plain"
					aria-pressed={timed}
					onclick={() => (timed = true)}>{tr("Time", "Tiempo")}</button
				>
			{/if}
		</div>
		{#each rows.slice(0, expanded ? undefined : 6) as row (row.key)}
			<button class="plain bar" onclick={() => openGenre(row.key)}
				><span>{genreName(row.key, tr)}</span>
				<i
					><b
						style:width={100 *
							(timed ? row.minutes / first.minutes : row.count / first.count) +
							"%"}
					></b></i
				>
				<strong>{timed ? duration(row.minutes) : row.count}</strong></button
			>
		{/each}
		{#if rows.length > 6}<button
				class="plain toggle"
				onclick={() => (expanded = !expanded)}
				>{expanded
					? tr("Show less", "Ver menos")
					: tr("All genres", "Todos los géneros") +
						" (" +
						rows.length +
						")"}</button
			>{/if}
		<p>
			{covered} / {s.titles.length}
			{tr(
				"titles tagged. A title can have multiple genres. Select one to see its titles.",
				"títulos con género. Un título puede tener varios géneros. Elige uno para ver su lista.",
			)}
		</p>
	</div>
</div>

<style>
	.genres {
		display: grid;
		grid-template-columns: 2fr 3fr;
		gap: 26px;
		align-items: start;
	}
	.lead {
		background: radial-gradient(
			ellipse at 50% 20%,
			var(--glow),
			var(--base) 78%
		);
		color: white;
		border-radius: 16px;
		text-align: center;
		padding: 30px 20px;
	}
	.covers {
		display: flex;
		justify-content: center;
		margin: 0 auto 25px;
		max-width: 330px;
	}
	.covers div {
		width: 33%;
		margin: 0 -3%;
		transform: rotate(9deg);
	}
	.covers div:first-child {
		transform: rotate(-9deg);
	}
	.covers div:nth-child(2),
	.covers div:only-child {
		transform: translateY(-6px);
		z-index: 1;
	}
	small {
		letter-spacing: 2px;
		text-transform: uppercase;
	}
	h2 {
		font-weight: 400;
		margin-right: auto;
	}
	.lead h2 {
		color: var(--pop);
		font-size: clamp(25px, 3vw, 38px);
		line-height: 1.12;
		margin: 9px auto;
	}
	.switch,
	.bar {
		display: flex;
		align-items: center;
		gap: 8px;
		margin-bottom: 9px;
	}
	.switch button,
	.toggle {
		font-size: 13px;
		border-radius: 6px;
		padding: 8px;
		background: var(--accent-color);
	}
	button[aria-pressed="true"],
	button.toggle:hover {
		background: var(--text-color);
		color: var(--bg-color);
	}
	button.bar {
		display: grid;
		grid-template-columns: 36% auto max-content;
		text-align: left;
		width: 100%;
		padding: 7px 4px;
		font-size: 14px;
	}
	button.bar:hover {
		background: var(--panel);
	}
	i,
	b {
		display: block;
		height: 10px;
		border-radius: 3px;
		background: var(--accent-color);
	}
	b {
		background: linear-gradient(90deg, var(--glow), var(--pop));
	}
	p {
		font-size: 14px;
		line-height: 1.5;
		margin-top: 12px;
	}
	@media (max-width: 680px) {
		.genres {
			grid-template-columns: 100%;
			gap: 16px;
		}
		.covers {
			max-width: 260px;
		}
	}
</style>
