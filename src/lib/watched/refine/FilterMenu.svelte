<script lang="ts">
	import tooltip from "@/lib/actions/tooltip";
	import Icon from "@/lib/Icon.svelte";
	import Menu, { type MenuConfig } from "@/lib/Menu.svelte";
	import SwitchTri from "@/lib/SwitchTri.svelte";
	import { store, clearActiveFilters } from "@/store.svelte";
	import type { Filters } from "@/types";

	interface Props extends Pick<MenuConfig, "trackEl"> {}

	let { trackEl }: Props = $props();

	function filterClicked(type: Exclude<keyof Filters, "meta">, f: string) {
		if (store.activeFilters[type]?.includes(f)) {
			store.activeFilters[type] = store.activeFilters[type]?.filter(
				(a) => a !== f,
			);
		} else {
			store.activeFilters[type] = [...store.activeFilters[type], f];
		}
		store.activeFilters = store.activeFilters;
		window.scrollTo({ top: 0 });
	}
</script>

<Menu width="200px" {trackEl}>
	<div class="title">
		<h4 class="norm sm-caps">type</h4>
		{#if store.hasActiveFilters}
			<button
				class="plain"
				use:tooltip={{ text: "Clear", pos: "left" }}
				onclick={() => {
					clearActiveFilters();
					window.scrollTo({ top: 0 });
				}}
			>
				<Icon i="close-circle" wh={18} />
			</button>
		{/if}
	</div>
	<div class="type-filter">
		<button
			class:active={store.activeFilters.type.includes("tv")}
			onclick={() => filterClicked("type", "tv")}
		>
			SHOW
		</button>
		<button
			class:active={store.activeFilters.type.includes("movie")}
			onclick={() => filterClicked("type", "movie")}
		>
			MOVIE
		</button>
		<button
			class:active={store.activeFilters.type.includes("book")}
			onclick={() => filterClicked("type", "book")}
		>
			BOOK
		</button>
		{#if store.serverFeatures?.games}
			<button
				class:active={store.activeFilters.type.includes("game")}
				onclick={() => filterClicked("type", "game")}
			>
				GAME
			</button>
		{/if}
	</div>
	<h4 class="norm sm-caps">status</h4>
	<button
		class={`plain ${store.activeFilters.status.includes("planned") ? "on" : ""}`}
		onclick={() => filterClicked("status", "planned")}
	>
		planned
	</button>
	<button
		class={`plain ${store.activeFilters.status.includes("watching") ? "on" : ""}`}
		onclick={() => filterClicked("status", "watching")}
	>
		watching
		{#if store.serverFeatures?.games}
			(playing)
		{/if}
	</button>
	<button
		class={`plain ${store.activeFilters.status.includes("finished") ? "on" : ""}`}
		onclick={() => filterClicked("status", "finished")}
	>
		finished
		{#if store.serverFeatures?.games}
			(played)
		{/if}
	</button>
	<button
		class={`plain ${store.activeFilters.status.includes("hold") ? "on" : ""}`}
		onclick={() => filterClicked("status", "hold")}
	>
		on hold
	</button>
	<button
		class={`plain ${store.activeFilters.status.includes("dropped") ? "on" : ""}`}
		onclick={() => filterClicked("status", "dropped")}
	>
		dropped
	</button>
	<h4 class="norm sm-caps">meta</h4>
	<div class="meta-filter">
		<div class="tri">
			<span>Thoughts</span>
			<SwitchTri
				value={store.activeFilters.meta.thoughts}
				onSwitch={(v) => {
					store.activeFilters.meta.thoughts = v;
					// HACK so the setter can save change to localStorage.
					store.activeFilters = store.activeFilters;
				}}
			/>
		</div>
		<div class="tri">
			<span>Rated</span>
			<SwitchTri
				value={store.activeFilters.meta.rated}
				onSwitch={(v) => {
					store.activeFilters.meta.rated = v;
					// HACK so the setter can save change to localStorage.
					store.activeFilters = store.activeFilters;
				}}
			/>
		</div>
	</div>
</Menu>

<style lang="scss">
	h4:not(:first-child) {
		margin-top: 8px;
		margin-bottom: 8px;
	}

	.title {
		display: flex;
		flex-flow: row;
		align-items: center;
		margin-bottom: 8px;
		gap: 5px;
		/* Always height of when clear filters btn is shown so there is no jump */
		min-height: 26px;

		button.plain {
			display: flex;
			align-items: center;
			justify-content: center;
			width: 28px;
			height: 26px;
			padding: 2px 3px;
			border-radius: 8px;

			&:first-of-type {
				margin-left: auto;
			}
		}
	}

	button.plain {
		text-transform: capitalize;
		position: relative;

		&.on::before {
			content: "\2713";
		}

		&::before {
			position: absolute;
			top: 4px;
			left: 7.5px;
			font-family:
				system-ui,
				-apple-system,
				BlinkMacSystemFont;
			font-size: 18px;
		}
	}

	.type-filter {
		display: flex;
		flex-flow: row;
		flex-wrap: wrap;
		gap: 3px;
		width: 100%;

		button {
			flex: 1 1 45%;
			padding: 8px 0;
			/* The !important overrides the border-radius set in <Menu> on hover for all buttons. */
			border-radius: 10px !important;
		}
	}

	.meta-filter {
		display: flex;
		flex-flow: column;
		gap: 5px;
	}

	.tri {
		display: flex;
		flex-flow: row;
		align-items: center;
		gap: 5px;

		span {
			margin-right: auto;
			font-size: 14px;
		}
	}
</style>
