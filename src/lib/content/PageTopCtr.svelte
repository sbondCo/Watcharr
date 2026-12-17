<script lang="ts">
	import type { Snippet } from "svelte";
	import PosterImage from "./PosterImage.svelte";

	interface Props {
		posterSrc?: string;
		details: Snippet;
		children?: Snippet;
	}

	const { posterSrc, details, children }: Props = $props();
</script>

<div class="content">
	<div class="details-wrap">
		<div class="details-container">
			{#if posterSrc}
				<PosterImage src={posterSrc} />
			{/if}

			<div class="details">
				{@render details()}
			</div>
		</div>
	</div>

	{#if children}
		{@render children()}
	{/if}
</div>

<style lang="scss">
	.content {
		margin-bottom: 15px;
	}

	/* Details container (the poster and details box) */
	.details-wrap {
		/* We use a min-height to ensure the elements below this wrapper are
	   not too far into the backdrop when the details-container is small. */
		min-height: 450px;
		display: flex;
		align-items: center;

		.details-container {
			display: flex;
			flex-flow: row;
			gap: 35px;
			max-width: 1100px;
			min-width: 100%;
			padding: 40px 80px;
			margin-left: auto;
			margin-right: auto;
			color: white;

			.details {
				display: flex;
				flex-flow: column;
				gap: 5px;
				width: 100%;

				background-color: rgba(0, 0, 0, 0.6);
				border-radius: 20px;
				padding: 20px;
				box-shadow: 0px 0px 14px -4px #000000;
			}

			@media screen and (min-width: 1100px) {
				min-width: 1100px;
			}

			@media screen and (max-width: 900px) {
				padding: 40px;
			}

			@media screen and (max-width: 720px) {
				padding: 40px 20px;
			}

			@media screen and (max-width: 630px) {
				flex-flow: column;
				align-items: center;
			}
		}
	}
</style>
