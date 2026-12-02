<script lang="ts">
	import PageTitle from "@/lib/generic/PageTitle.svelte";
	import ActiveRefiners from "./ActiveRefiners.svelte";
	import PageRefine from "./PageRefine.svelte";

	interface Props {
		title: string;
		totalResults: number;
		hiddenResults: number;
	}

	let { title = "List", totalResults, hiddenResults }: Props = $props();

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
		<ActiveRefiners />
	{/snippet}
	{#snippet right()}
		<PageRefine />
	{/snippet}
</PageTitle>
