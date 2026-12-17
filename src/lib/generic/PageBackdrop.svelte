<script lang="ts">
	interface Props {
		src: string;
		/**
		 * Simple fix for low res images being used as the backdrop.
		 * Currently this is the case for OpenLibrary book support since we
		 * reuse the cover image, which isn't high res so we "cover up" its
		 * pixelation with some styling.
		 * NOTE: We could potentially extend this support by dropping this prop
		 * and checking the actual image dimensions/resolution when it loads, if
		 * its too low then automatically adding the cover up styles.
		 */
		coverUpBadBackdrop?: boolean;
	}

	let { src, coverUpBadBackdrop = false }: Props = $props();

	let backdropLoaded = $state(false);
</script>

<div class="backdrop" class:coverUpBadBackdrop>
	<img
		{src}
		alt=""
		class:loaded={backdropLoaded}
		onload={() => (backdropLoaded = true)}
	/>
	<div class="mask"></div>
</div>

<style lang="scss">
	div.backdrop {
		$w: 1920px;
		$h: 800px;

		position: absolute;
		top: 0;
		left: 0;
		width: 100%;
		max-width: $w;
		height: $h;
		left: 50%;
		transform: translateX(-50%);
		overflow: hidden;
		pointer-events: none;
		z-index: -1;

		img {
			position: absolute;
			left: 50%;
			transform: translateX(-50%);
			opacity: 0;
			transition: opacity 150ms ease-in;
			/* We force the width and height so if we have a very small image
			to display, it stretches. */
			width: $w;
			height: $h;
			object-fit: cover;

			&.loaded {
				opacity: 1;
			}
		}

		.mask {
			display: block;
			position: absolute;
			width: 100%;
			height: 100%;
			top: 0;
			left: 0;
			background-repeat: no-repeat;
			/* I stole this gradient from letterboxd!!! IM SO SORRY IT JUST LOOKED TOO AMAZING WAAAAAGHGHHH */
			background-image: $blended-mask;
		}
	}

	div.coverUpBadBackdrop {
		filter: blur(7px);
	}
</style>
