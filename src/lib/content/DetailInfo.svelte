<script lang="ts">
	import tooltip from "../actions/tooltip";

	type DetailInfoItemValue = string | number | Date | undefined;

	export interface DetailInfoItem {
		title: string;
		value?: DetailInfoItemValue;
		link?: string;
		tooltip?: string;
	}

	interface Props {
		infos: DetailInfoItem[];
	}

	const { infos }: Props = $props();

	/**
	 * Parse value `v` as required returning something we can display to user.
	 */
	function value(v: DetailInfoItemValue): string | number | undefined {
		if (!v) {
			return;
		}

		switch (typeof v) {
			case "string":
			case "number":
				return v;
			case "object":
				if (v instanceof Date && !isNaN(v.getTime())) {
					return v.toLocaleDateString();
				}
		}
	}
</script>

<div class="detail-info">
	{#each infos as inf (inf.title)}
		{@const v = value(inf.value)}
		{#if v}
			<div
				use:tooltip={{
					text: `${inf.tooltip}`,
					condition: Boolean(inf.tooltip),
				}}
			>
				<span>{inf.title}</span>

				{#if inf.link}
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
					<a href={inf.link}>
						{v}
					</a>
				{:else}
					<span>{v}</span>
				{/if}
			</div>
		{/if}
	{/each}
</div>

<style lang="scss">
	.detail-info {
		display: flex;
		flex-wrap: wrap;
		gap: 15px 30px;
		/* margin-top: 10px; */
		font-size: 14px;

		div {
			display: flex;
			flex-flow: column;

			span:first-child {
				font-weight: bold;
			}

			a {
				color: white;
				text-decoration: underline;
			}
		}
	}
</style>
