<script lang="ts">
	import { formats, renderCard, type Format } from "./image";
	import { themes, type Theme, type Translate } from "./presentation";
	import type { Summary } from "./summary";
	import Spinner from "@/lib/Spinner.svelte";
	let {
		summary,
		year,
		theme = $bindable(),
		tr,
	}: { summary: Summary; year: number; theme: Theme; tr: Translate } = $props();
	let format = $state<Format>("portrait");
	let url = $state("");
	let failed = $state(false);
	function download() {
		const link = document.createElement("a");
		link.href = url;
		link.download = `Watcharr-${year}-${format}-${theme}.png`;
		link.click();
	}
	let labels = $derived({
		portrait: tr("Poster", "Póster"),
		story: tr("Story", "Historia"),
		square: tr("Mosaic", "Mosaico"),
		landscape: tr("Wide", "Panorámica"),
	});
	$effect(() => {
		let disposed = false,
			objectUrl = "";
		url = "";
		failed = false;
		renderCard(summary, year, theme, format, tr)
			.then((blob) => {
				if (!disposed) {
					objectUrl = URL.createObjectURL(blob);
					url = objectUrl;
				}
			})
			.catch(() => {
				if (!disposed) failed = true;
			});
		return () => {
			disposed = true;
			if (objectUrl) URL.revokeObjectURL(objectUrl);
		};
	});
</script>

<h2>{tr("Export image", "Exportar imagen")}</h2>
<div class="options">
	<select aria-label={tr("Format", "Formato")} bind:value={format}>
		{#each Object.entries(formats) as [key, size] (key)}
			<option value={key}>{labels[key as Format]} · {size.join(" × ")}</option>
		{/each}
	</select>
	<select aria-label={tr("Theme", "Tema")} bind:value={theme}>
		{#each Object.keys(themes) as name (name)}<option>{name}</option>{/each}
	</select>
</div>
{#if url}
	<img src={url} alt={tr("Image preview", "Vista previa")} />
	<button onclick={download}>{tr("Download PNG", "Descargar PNG")}</button>
{:else if failed}
	<p>{tr("Could not create image.", "No se pudo crear la imagen.")}</p>
{:else}
	<Spinner />
{/if}

<style>
	.options {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin: 16px 0;
	}
	select {
		min-width: 0;
		flex: auto;
		background: var(--bg-color);
		color: inherit;
		border: 1px solid var(--bg-color-accent);
		padding: 10px;
		border-radius: 6px;
	}
	img {
		display: block;
		width: 100%;
		height: auto;
		max-height: 58dvh;
		object-fit: contain;
		margin-bottom: 16px;
	}
</style>
