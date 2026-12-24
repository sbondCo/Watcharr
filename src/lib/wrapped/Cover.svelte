<script lang="ts">
	import type { Title } from "./summary";
	import { posterUrl } from "./presentation";
	let { title, lazy = false }: { title: Title; lazy?: boolean } = $props();
	let failed = $state(false);
</script>

<span class="cover">
	{#if title.poster_path && !failed}
		<img
			src={posterUrl(title)}
			alt={title.title}
			loading={lazy ? "lazy" : "eager"}
			onerror={() => (failed = true)}
		/>
	{:else}<span>{title.title}</span>{/if}
</span>

<style>
	.cover {
		display: grid;
		place-items: center;
		position: relative;
		overflow: hidden;
		width: 100%;
		aspect-ratio: 2/3;
		border-radius: 8px;
		background: linear-gradient(145deg, #38374b, #18171c);
		color: white;
		box-shadow: 0 6px 18px #0002;
	}
	.cover:after {
		content: "";
		position: absolute;
		inset: 0;
		border: 1px solid #ffffff26;
		border-radius: inherit;
	}
	.cover span {
		font-family: Shrikhand, sans-serif;
		overflow-wrap: anywhere;
		padding: 10px;
		text-align: center;
	}
	img {
		position: absolute;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
</style>
