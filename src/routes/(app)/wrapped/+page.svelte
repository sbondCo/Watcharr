<script lang="ts">
	import { req } from "@/lib/util/api";
	import Spinner from "@/lib/Spinner.svelte";
	import Error from "@/lib/Error.svelte";
	import { history, type HistoryItem } from "@/lib/wrapped/summary";
	import { themes, type Theme } from "@/lib/wrapped/presentation";
	import Wrapped from "@/lib/wrapped/Wrapped.svelte";
	import { onDestroy } from "svelte";
	const controller = new AbortController();
	onDestroy(() => controller.abort());
	async function getYears() {
		const rows = await req.get<HistoryItem[]>("/watched", {
			signal: AbortSignal.any([controller.signal, AbortSignal.timeout(60000)]),
			cache: "no-store",
		});
		const years = history(rows || []);
		return [...years.keys()]
			.sort((a, b) => b - a)
			.map((year) => ({ year, plays: years.get(year)! }));
	}
	let request = $state.raw(getYears());
	let index = $state(0);
	let theme = $state<Theme>("Watcharr");
	let locale = $state(navigator.language.startsWith("es") ? "es" : "en");
	let tr = $derived(
		locale === "es" ? (_en: string, es: string) => es : (en: string) => en,
	);
</script>

<svelte:head><title>Wrapped · Watcharr</title></svelte:head>
<main lang={locale}>
	{#await request}
		<Spinner />
	{:then years}
		<div class="toolbar">
			<h2>{tr("My year on screen", "Mi año en pantalla")}</h2>
			<div>
				{#if years.length}
					<select aria-label={tr("Year", "Año")} bind:value={index}>
						{#each years as item, i (item.year)}<option value={i}
								>{item.year}</option
							>{/each}
					</select>
					<select aria-label={tr("Theme", "Tema")} bind:value={theme}>
						{#each Object.keys(themes) as name (name)}<option>{name}</option
							>{/each}
					</select>
				{/if}
				<select aria-label={tr("Language", "Idioma")} bind:value={locale}
					><option value="en">English</option><option value="es">Español</option
					></select
				>
			</div>
		</div>
		{#if years.length}
			{#key index}
				<Wrapped {...years[index]} bind:theme {tr} {locale} />
			{/key}
		{:else}
			<p>
				{tr(
					"No viewing history yet. Finish a movie or episode to start your Wrapped.",
					"Aún no hay visionados. Marca una película o episodio como visto para empezar tu Wrapped.",
				)}
			</p>
		{/if}
	{:catch err}
		<Error
			error={err}
			pretty={tr(
				"Could not load your history",
				"No se pudo cargar tu historial",
			)}
			onRetry={() => {
				request = getYears();
			}}
		/>
	{/await}
</main>

<style>
	main {
		width: min(1140px, 94%);
		margin: 0 auto 72px;
	}
	.toolbar,
	.toolbar div {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
		flex-wrap: wrap;
	}
	.toolbar {
		margin-bottom: 20px;
	}
	h2 {
		font-weight: 400;
	}
	select {
		font-weight: 600;
		background: var(--bg-color);
		color: inherit;
		border: 1px solid var(--bg-color-accent);
		padding: 9px;
		border-radius: 6px;
		min-width: 0;
	}
	@media (max-width: 500px) {
		.toolbar div {
			width: 100%;
			gap: 5px;
		}
		select {
			flex: 1;
			padding: 8px 4px;
		}
	}
</style>
