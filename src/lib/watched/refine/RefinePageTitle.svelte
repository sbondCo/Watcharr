<script lang="ts">
	import PageTitle from "@/lib/generic/PageTitle.svelte";
	import ActiveRefiners from "./ActiveRefiners.svelte";
	import PageRefine from "./PageRefine.svelte";
	import type { Snippet } from "svelte";

	interface Props {
		title: string;
		totalResults: number;
		hiddenResults: number;
		/** Shown in the middle instead of the active sort/filter chips. */
		middle?: Snippet;
	}

	let {
		title = "List",
		totalResults,
		hiddenResults,
		middle: middleOverride,
	}: Props = $props();

	let countBadge = $derived.by(() => {
		let str = `${totalResults}`;
		if (hiddenResults) {
			str += ` of ${totalResults + hiddenResults}`;
		}
		return str;
	});
</script>

<PageTitle {title} {countBadge}>
	{#snippet middle()}
		{#if middleOverride}
			{@render middleOverride()}
		{:else}
			<ActiveRefiners />
		{/if}
	{/snippet}
	{#snippet right()}
		<PageRefine />
	{/snippet}
</PageTitle>
