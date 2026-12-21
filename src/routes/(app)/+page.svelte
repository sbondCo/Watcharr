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
	import ActiveRefiners from "@/lib/watched/refine/ActiveRefiners.svelte";
	import {
		clearActiveFilters,
		setWatchedListMode,
		store,
	} from "@/store.svelte";
	import { type Media, type PaginationResponse } from "@/types";
	import { onDestroy, untrack } from "svelte";

	const scroll = infScroll({ callback: onScrollToBottom });
	const dataLoader = paginatedLoader<Media, undefined>(load);

	let nextLoadParams: {
		page: number;
		[x: string]: unknown;
	} = $derived({
		page: dataLoader.state.page + 1,
		...store.sortAndFiltersForQueryParams,
	});

	// True when the type filter is set to exactly this single media type.
	function isTypeOnly(t: string): boolean {
		return (
			store.activeFilters?.type?.length === 1 &&
			store.activeFilters.type[0] === t
		);
	}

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
				dataLoader.reset();
				dataLoader.runFn();
			});
		}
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
>
	{#snippet middle()}
		<div class="type-toggle">
			<div class="segments">
				<button
					class="plain"
					data-active={!store.activeFilters?.type?.length}
					onclick={() => setWatchedListMode("all")}
				>
					All
				</button>
				<button
					class="plain"
					data-active={isTypeOnly("tv")}
					onclick={() => setWatchedListMode("tv")}
				>
					<Icon i="tv" wh={18} /> TV Shows
				</button>
				<button
					class="plain"
					data-active={isTypeOnly("movie")}
					onclick={() => setWatchedListMode("movie")}
				>
					<Icon i="film" wh={18} /> Movies
				</button>
				<button
					class="plain"
					data-active={isTypeOnly("book")}
					onclick={() => setWatchedListMode("book")}
				>
					<Icon i="book" wh={18} /> Books
				</button>
			</div>
			<!-- Only what departs from the defaults: the segments already say the
			     type, and Date Added is what you get unless you choose. -->
			<ActiveRefiners compact />
		</div>
	{/snippet}
</RefinePageTitle>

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
	.type-toggle {
		display: flex;
		flex-flow: row;
		flex-wrap: wrap;
		align-items: center;
		gap: 6px 14px;
		justify-content: center;

		.segments {
			display: flex;
			flex-flow: row;
			flex-wrap: wrap;
			gap: 6px;
			justify-content: center;
		}

		button {
			display: flex;
			flex-flow: row;
			align-items: center;
			gap: 6px;
			padding: 6px 12px;
			border-radius: 8px;
			font-size: 14px;
			color: $text-color;
			fill: $text-color;
			transition:
				background-color 150ms ease,
				color 150ms ease,
				outline 150ms ease;

			&:hover,
			&[data-active="true"] {
				color: $bg-color;
				fill: $bg-color;
				background-color: $accent-color-hover;
			}

			&[data-active="true"] {
				outline: 3px solid $accent-color;
			}
		}
	}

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
