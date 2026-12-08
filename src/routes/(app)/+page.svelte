<script lang="ts">
	import { goto } from "$app/navigation";
	import { resolve } from "$app/paths";
	import Error from "@/lib/Error.svelte";
	import Icon from "@/lib/Icon.svelte";
	import Poster from "@/lib/poster/Poster.svelte";
	import PosterList from "@/lib/poster/PosterList.svelte";
	import Spinner from "@/lib/Spinner.svelte";
	import { req } from "@/lib/util/api";
	import infScroll from "@/lib/util/infScroll";
	import paginatedLoader from "@/lib/util/paginatedLoader.svelte";
	import RefinePageTitle from "@/lib/watched/refine/RefinePageTitle.svelte";
	import { clearActiveFilters, store } from "@/store.svelte";
	import { type Media, type PaginationResponse } from "@/types";
	import { onDestroy, tick, untrack } from "svelte";
	import type { Snapshot } from "./$types";

	const scroll = infScroll({ callback: onScrollToBottom });
	const dataLoader = paginatedLoader<Media, undefined>(load);

	let nextLoadParams: {
		page: number;
		[x: string]: unknown;
	} = $derived({
		page: dataLoader.state.page + 1,
		...store.sortAndFiltersForQueryParams,
	});

	async function load(signal: AbortSignal) {
		console.debug("load: loadParams:", nextLoadParams);
		if (nextLoadParams.page === dataLoader.state.page) {
			console.warn("load: Already on this page, not loading it again!");
			return;
		}
		const r = await req.get<PaginationResponse<Media, undefined>>(`/watched`, {
			params: nextLoadParams,
			signal,
		});
		scroll.dataLoaded();
		return r;
	}

	async function onScrollToBottom() {
		// If an error is being shown, no more infinite scroll.
		if (dataLoader.state.reqLoadError) {
			return;
		}
		dataLoader.runFn();
	}

	// NOTE: This effect also handles initial load of data.
	$effect(() => {
		// When our sort/filter query params change,
		// load our list again.
		// Since it exists at load, this performs our
		// initial load of data too.
		if (store.sortAndFiltersForQueryParams) {
			untrack(() => {
				// We don't want to trigger another re-run of this
				// effect when state inside these funcs changes.
				// Filters changed, don't try to restore an old scroll position.
				restoreTo = undefined;
				dataLoader.reset();
				dataLoader.runFn();
			});
		}
	});

	// Position to restore when coming back to this page (eg: with the
	// browsers back button), set by `snapshot.restore` below.
	let restoreTo: { page: number; scrollY: number } | undefined = $state();

	// SvelteKit calls capture when we leave this page and restore when we come
	// back to it, so the user doesn't lose their place in the list (#1116).
	export const snapshot: Snapshot<{ page: number; scrollY: number }> = {
		capture: () => ({ page: dataLoader.state.page, scrollY: window.scrollY }),
		restore: (v) => {
			if (v.page > 1 || v.scrollY > 0) {
				restoreTo = v;
			}
		},
	};

	// Load the pages we had before, one at a time, then scroll back.
	$effect(() => {
		if (!restoreTo || dataLoader.state.reqLoading) {
			return;
		}
		if (
			!dataLoader.state.reqLoadError &&
			dataLoader.state.page < restoreTo.page &&
			dataLoader.state.page < dataLoader.state.pageMax
		) {
			untrack(() => dataLoader.runFn());
			return;
		}
		const y = restoreTo.scrollY;
		restoreTo = undefined;
		// Wait for the last page to render before scrolling.
		tick().then(() => window.scrollTo(0, y));
	});

	onDestroy(() => {
		console.log("MAIN PAGE DESTROYED");
		scroll.destroy();
		dataLoader.abortReq("page destroyed");
	});
</script>

<svelte:head>
	<title>Watched List</title>
</svelte:head>

<!-- <span
	style="position: fixed; top: 80px; background-color: white; color: black; z-index: 60;"
>
	<b>listPage</b>: {dataLoader.state.page}
	listPageMax: {dataLoader.state.pageMax}
	listLoading: {dataLoader.state.reqLoading}
	<b>sort:</b>
	{JSON.stringify(store.activeSort)}
	<b>filter:</b>
	{JSON.stringify(store.activeFilters)}
	<b>queryp:</b>
	{JSON.stringify(store.sortAndFiltersForQueryParams)}
	paginatedLoader.state.meta: {JSON.stringify(dataLoader.state.meta)}
</span> -->

<RefinePageTitle
	title="Your List"
	totalResults={dataLoader.state.totalResults}
	hiddenResults={dataLoader.state.hiddenResults}
></RefinePageTitle>

<PosterList>
	{#if dataLoader.state.data?.length > 0}
		{#each dataLoader.state.data as w, i (`${i}-${w.type}`)}
			{#if w}
				<Poster
					bind:watched={dataLoader.state.data[i].watched}
					media={w}
					fluidSize={true}
				/>
			{/if}
		{/each}
	{:else if !dataLoader.state.reqLoading && !dataLoader.state.reqLoadError}
		<div class="empty-list">
			<Icon i={store.hasActiveFilters ? "filter-circle" : "reel"} wh={80} />
			<h2 class="norm">Your list looks empty!</h2>
			<h4 class="norm">
				Try {`${store.hasActiveFilters ? "removing your active filters or" : ""}`}
				searching for something you would like to add.
			</h4>
			{#if !store.hasActiveFilters}
				<button onclick={() => goto(resolve("/import"))}>Import</button>
			{/if}
			{#if store.hasActiveFilters}
				<button onclick={() => clearActiveFilters()}>Clear Filters</button>
			{/if}
		</div>
	{/if}
</PosterList>

{#if dataLoader.state.reqLoading}
	<div style="margin-bottom: 60px;">
		<Spinner />
	</div>
{/if}

{#if dataLoader.state.reqLoadError}
	<div style="margin-bottom: 60px;">
		<Error
			pretty="Failed to load results!"
			error={dataLoader.state.reqLoadError}
			onRetry={() => {
				dataLoader.state.reqLoadError = undefined;
				dataLoader.runFn();
			}}
		/>
	</div>
{/if}

<!-- TODO: A 'That's it' message when you reach bottom of your list? -->
<!-- {#if !dataLoader.state.reqLoadError && dataLoader.state.page === dataLoader.state.pageMax}
	<b>That's it!</b>
{/if} -->

<style lang="scss">
	.empty-list {
		display: flex;
		flex-flow: column;
		gap: 5px;
		align-items: center;
		max-width: 400px;

		h2 {
			margin-top: 10px;
		}

		h4 {
			font-weight: normal;
			text-align: center;
		}

		button {
			width: max-content;
			padding-left: 20px;
			padding-right: 20px;
			margin-top: 15px;
		}
	}
</style>
