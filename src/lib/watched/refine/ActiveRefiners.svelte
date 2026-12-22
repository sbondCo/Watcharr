<script lang="ts">
	import Chip from "@/lib/generic/Chip.svelte";
	import Icon from "@/lib/Icon.svelte";
	import { defaultSort, store } from "@/store.svelte";
	import { sortToReadable } from "./refiners";

	interface Props {
		/**
		 * Only what departs from the defaults, for the home page, whose
		 * type segments already say the type: no type chips, and no sort chip
		 * for the default sort.
		 */
		compact?: boolean;
	}

	let { compact = false }: Props = $props();

	const showSort = $derived(
		!!store.activeSort?.[0] &&
			!(
				compact &&
				store.activeSort[0] === defaultSort[0] &&
				store.activeSort[1] === defaultSort[1]
			),
	);

	function triStateColor(b: boolean) {
		if (b) {
			return "success";
		}
		return "error";
	}
</script>

<div class="list">
	{#if showSort && store.activeSort[0]}
		<Chip body={sortToReadable(store.activeSort[0])}>
			{#snippet icon()}
				<Icon
					i="arrow"
					facing={store.activeSort[1] === "UP" ? "up" : "down"}
					wh="18"
				/>
			{/snippet}
		</Chip>
	{/if}

	{#snippet filterIcon()}
		<Icon i="add" wh="16" />
	{/snippet}

	{#snippet filterIconNeg()}
		<Icon i="minus" wh="16" />
	{/snippet}

	{#if store.activeFilters.type}
		{#each compact ? [] : store.activeFilters.type as t (t)}
			<Chip body={t === "tv" ? "show" : t} bg="success" icon={filterIcon} />
		{/each}
		{#each store.activeFilters.status as s (s)}
			<Chip body={s} bg="success" icon={filterIcon} />
		{/each}
	{/if}

	{#if store.activeFilters.meta}
		{#if store.activeFilters.meta.thoughts != undefined}
			<Chip
				body="thoughts"
				bg={triStateColor(store.activeFilters.meta.thoughts)}
				icon={store.activeFilters.meta.thoughts ? filterIcon : filterIconNeg}
			/>
		{/if}
		{#if store.activeFilters.meta.rated != undefined}
			<Chip
				body="rated"
				bg={triStateColor(store.activeFilters.meta.rated)}
				icon={store.activeFilters.meta.rated ? filterIcon : filterIconNeg}
			/>
		{/if}
	{/if}
</div>

<style lang="scss">
	.list {
		display: flex;
		flex-flow: row;
		flex-wrap: wrap;
		gap: 5px;
		text-transform: capitalize;
	}
</style>
