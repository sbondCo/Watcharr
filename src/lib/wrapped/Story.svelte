<script lang="ts">
	import type { Moment } from "./highlights";
	import type { Summary } from "./summary";
	import type { Translate } from "./presentation";
	import { genreName } from "./genres";
	import Cover from "./Cover.svelte";
	import YearGrid from "./YearGrid.svelte";

	let {
		line,
		summary: s,
		year,
		tr,
		locale,
	}: {
		line: Moment;
		summary: Summary;
		year: number;
		tr: Translate;
		locale: string;
	} = $props();
	const scene = $derived(line.scene);
	const gap = $derived(s.comparison.biggest);
	const episodes = $derived(
		scene === "marathon" ? s.marathon : s.byEpisode[0]?.episodes || 0,
	);
	const format = (n: number) =>
		n.toLocaleString(locale, { maximumFractionDigits: 2 });
</script>

<div class="frame {scene}" aria-live="polite">
	<p>{line.label}</p>
	<div class="stage" aria-hidden="true">
		{#if scene === "calendar"}
			<YearGrid summary={s} {year} {locale} {tr} />
		{:else if scene === "months"}
			<div class="bars">
				{#each s.months as count, i (i)}
					<div style:--delay={i * 55 + "ms"}>
						<b>{count}</b><i
							class:peak={count === s.months[s.peak]}
							style:height={(count / s.months[s.peak]) * 80 + "%"}
						></i>{new Date(year, i, 1).toLocaleString(locale, {
							month: "narrow",
						})}
					</div>
				{/each}
			</div>
		{:else if scene === "versus" && gap}
			<div class="duel">
				<div class="art"><Cover title={line.title} /></div>
				{#each [[tr("You", "Tú"), gap.title.rating], ["TMDB", gap.tmdb]] as [name, n], i (name)}
					<div class="score" style:--delay={i * 240 + "ms"}>
						<strong>{name}</strong><b>{format(Number(n))}</b><i
							style:width={Number(n) * 10 + "%"}
						></i>
					</div>
				{/each}
			</div>
		{:else if scene === "genres"}
			<div class="list">
				{#each s.genres.slice(0, 4) as [key, n], i (key)}
					<div style:--delay={i * 140 + "ms"}>
						<strong>{genreName(key, tr)}</strong><b>{n}</b><i
							style:width={(100 * n) / s.genres[0][1] + "%"}
						></i>
					</div>
				{/each}
			</div>
		{:else if scene === "credits"}
			<div class="wall">
				{#each line.cast as title, i (title.id)}<div
						style:--delay={i * 75 + "ms"}
					>
						<Cover {title} />
					</div>{/each}
			</div>
		{:else if scene === "pair" || scene === "podium"}
			<div class="fan">
				{#each line.cast as title, i (title.id)}
					<div
						style:--n={i === 0 ? 0 : i === 1 ? -1 : 1}
						style:--delay={i * 120 + "ms"}
					>
						<Cover {title} />{#if scene === "podium"}<strong
								>★ {format(title.rating)}</strong
							>{/if}
					</div>
				{/each}
			</div>
		{:else if scene === "clock"}
			<div class="dial">
				<div class="art"><Cover title={line.title} /></div>
			</div>
		{:else if scene === "episodes" || scene === "marathon"}
			<div class="strip">
				<div class="art"><Cover title={line.title} /></div>
				<b>×{episodes}</b>
				<div class="steps">
					{#each Array(Math.min(episodes, 24)).keys() as i (i)}<i
							style:--delay={i * 50 + "ms"}
						></i>{/each}
				</div>
			</div>
		{:else if scene === "ticket"}
			<div class="stub">
				<div><Cover title={line.title} /></div>
				<strong>WATCHARR<br />{year}</strong>
			</div>
		{:else}
			<div class="cinema">
				<div class="art"><Cover title={line.title} /></div>
			</div>
		{/if}
	</div>
	<div class="caption">
		<h2>{line.value}</h2>
		<span>{line.note}</span>
	</div>
</div>

<style>
	.frame {
		--height: min(37dvh, 350px);
		display: grid;
		grid-template-rows: auto var(--height) auto;
		gap: clamp(12px, 3dvh, 24px);
		align-items: center;
		isolation: isolate;
	}
	p {
		color: var(--pop);
		letter-spacing: 2px;
		text-transform: uppercase;
		font-size: 12px;
		font-weight: bold;
	}
	h2 {
		font:
			400 clamp(25px, 4.5dvh, 43px)/1.08 Shrikhand,
			sans-serif;
		color: var(--pop);
		overflow-wrap: anywhere;
		margin-bottom: 12px;
	}
	.caption {
		line-height: 1.45;
		text-wrap: pretty;
		overflow-wrap: anywhere;
		min-height: 16dvh;
	}
	.stage,
	.fan,
	.cinema,
	.dial,
	.strip {
		display: grid;
		place-items: center;
		position: relative;
		height: 100%;
		width: 100%;
		min-width: 0;
	}
	.art {
		width: min(55%, calc(var(--height) * 0.63));
		position: relative;
	}
	.cinema:before,
	.fan:before {
		content: "";
		position: absolute;
		inset: -12% 0;
		z-index: -1;
		background: repeating-conic-gradient(
			from 6deg,
			var(--pop) 0deg 8deg,
			transparent 9deg 21deg
		);
		mask-image: radial-gradient(closest-side, black, transparent);
		opacity: 0.48;
	}
	.cinema .art {
		transform: rotate(-6deg);
		box-shadow: 0 12px 30px #0007;
	}
	.fan > div {
		grid-area: 1/1;
		width: min(40%, calc(var(--height) * 0.52));
		transform: translateX(calc(var(--n) * 72%)) rotate(calc(var(--n) * 12deg));
		position: relative;
	}
	.fan > div:first-child {
		z-index: 1;
		transform: translateY(-8%);
	}
	.fan strong {
		position: absolute;
		bottom: -12px;
		left: 50%;
		transform: translateX(-50%);
		white-space: nowrap;
		background: var(--pop);
		color: var(--base);
		padding: 5px 12px;
		border-radius: 20px;
	}
	.wall {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 7px;
		width: min(100%, calc(var(--height) * 0.61));
		transform: rotate(-6deg);
	}
	.wall > div:only-child {
		grid-column: 2;
	}
	.wall > div:nth-child(3n + 2) {
		transform: translateY(-10%);
	}
	.credits .caption {
		position: relative;
	}
	.dial {
		width: var(--height);
		max-width: 100%;
		aspect-ratio: 1;
		height: auto;
	}
	.dial:before {
		content: "";
		position: absolute;
		inset: 0;
		border-radius: 50%;
		background: repeating-conic-gradient(
			var(--pop) 0deg 2deg,
			transparent 2deg 6deg
		);
		mask-image: radial-gradient(circle closest-side, transparent 81%, #000 82%);
	}
	.dial .art {
		width: 42%;
		transform: rotate(7deg);
	}
	.strip .art {
		transform: translateX(-20%) rotate(-7deg);
		width: min(48%, calc(var(--height) * 0.57));
	}
	.strip b {
		position: absolute;
		transform: rotate(8deg);
		right: 6%;
		font:
			400 clamp(46px, 10dvh, 94px)/1 Shrikhand,
			sans-serif;
		color: var(--pop);
		text-shadow: 3px 4px var(--base);
	}
	.steps {
		display: flex;
		width: 86%;
		gap: 3px;
	}
	.steps i {
		flex: 1;
		background: var(--pop);
		height: 7px;
		border-radius: 3px;
	}
	.stub {
		background: var(--pop);
		color: var(--base);
		width: min(92%, calc(var(--height) * 1.25));
		display: flex;
		align-items: center;
		gap: 4%;
		padding: 4%;
		transform: rotate(-8deg);
		border-radius: 12px;
		box-shadow: 0 14px 0 #0005;
	}
	.stub div {
		width: 43%;
	}
	.stub strong {
		flex: 1;
		border-left: 2px dashed;
		font-size: clamp(11px, 2.4dvh, 18px);
		padding: 7% 0;
		letter-spacing: 1px;
	}
	.bars {
		display: flex;
		gap: 4px;
		width: 100%;
		height: 90%;
	}
	.bars div {
		display: flex;
		flex-direction: column;
		justify-content: end;
		align-items: center;
		gap: 6px;
		flex: 1;
		font-size: 12px;
	}
	.bars i {
		width: 100%;
		background: #fffa;
		border-radius: 6px 6px 0 0;
		transform-origin: bottom;
		min-height: 2px;
	}
	.bars .peak {
		background: var(--pop);
	}
	.list,
	.duel {
		width: 92%;
		display: grid;
		gap: clamp(10px, 2dvh, 22px);
	}
	.duel .art {
		width: min(27%, 16dvh);
		margin: auto;
	}
	.list div,
	.score {
		display: grid;
		grid-template-columns: 1fr auto;
		text-align: left;
		gap: 6px;
	}
	.list i,
	.score i {
		height: clamp(8px, 2dvh, 18px);
		background: var(--pop);
		border-radius: 4px;
		grid-column: 1/-1;
		transform-origin: left;
	}
	.score:last-child i {
		background: white;
	}
	@media (prefers-reduced-motion: no-preference) {
		.caption,
		p {
			animation: rise 0.52s 0.14s both;
		}
		p {
			animation-delay: 0s;
		}
		.credits .caption {
			animation: roll 1.2s both;
		}
		.bars i,
		.steps i {
			animation: grow 0.6s var(--delay) both;
		}
		.score i,
		.list i {
			animation: fill 0.9s var(--delay) both;
		}
		.art,
		.stub,
		.fan > div,
		.strip b {
			animation: deal 0.7s var(--delay, 0s) cubic-bezier(0.15, 0.83, 0.3, 1.15)
				both;
		}
		.strip b {
			animation-delay: 0.3s;
		}
		.wall > div {
			animation: roll 0.75s var(--delay) both;
		}
		.cinema:before,
		.fan:before,
		.dial:before {
			animation: turn 18s linear infinite;
		}
	}
	@keyframes rise {
		from {
			opacity: 0;
			translate: 0 18px;
		}
	}
	@keyframes roll {
		from {
			opacity: 0;
			translate: 0 65%;
		}
	}
	@keyframes deal {
		from {
			opacity: 0;
			scale: 0.5;
			rotate: -20deg;
			translate: -20% 12%;
		}
	}
	@keyframes grow {
		from {
			scale: 1 0;
		}
	}
	@keyframes fill {
		from {
			scale: 0 1;
		}
	}
	@keyframes turn {
		to {
			rotate: 360deg;
		}
	}
	@media (max-height: 740px) {
		.frame {
			--height: 32dvh;
			gap: 12px;
		}
		.caption {
			min-height: 0;
			font-size: 14px;
		}
		h2 {
			font-size: clamp(22px, 4dvh, 30px);
		}
	}
	@media (max-height: 520px) {
		.frame {
			--height: 42dvh;
		}
		.caption {
			font-size: 14px;
		}
		.duel .art {
			display: none;
		}
	}
</style>
