<script lang="ts">
	import { dayKey, type Summary } from "./summary";
	import type { Translate } from "./presentation";
	let {
		summary: s,
		year,
		locale,
		tr,
		openDay,
	}: {
		summary: Summary;
		year: number;
		locale: string;
		tr: Translate;
		openDay?: (key: string) => void;
	} = $props();
	const months = $derived.by(() => {
		const fmt = new Intl.DateTimeFormat(locale, {
			day: "numeric",
			month: "long",
		});
		return Array.from({ length: 12 }, (_, m) => {
			const first = new Date(year, m, 1);
			return {
				name: first.toLocaleString(locale, { month: "short" }),
				start: ((first.getDay() + 6) % 7) + 1,
				days: Array.from(
					{ length: new Date(year, m + 1, 0).getDate() },
					(_, d) => {
						const date = new Date(year, m, d + 1);
						const key = dayKey(date),
							count = s.days.get(key)?.length || 0;
						return {
							key,
							count,
							label:
								fmt.format(date) +
								" · " +
								count +
								" " +
								(count === 1
									? tr("entry", "registro")
									: tr("entries", "registros")),
						};
					},
				),
			};
		});
	});
	let grid: HTMLDivElement;
	let focusDay = $state("");
	function move(e: KeyboardEvent) {
		const keys = ["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown"];
		if (!keys.includes(e.key)) return;
		e.preventDefault();
		const items = [
			...grid.querySelectorAll<HTMLButtonElement>("button:enabled"),
		];
		const direction = keys.indexOf(e.key) % 2 ? 1 : -1;
		items[
			items.indexOf(e.currentTarget as HTMLButtonElement) + direction
		]?.focus();
	}
</script>

{#if openDay}
	<div class="legend">
		<b>{s.days.size} {tr("active days", "días activos")}</b>
		<span
			>{tr("Entries", "Registros")}{#each [0, 1, 2, 3, 4] as n (n)}<i data-n={n}
				></i>{n}{n === 4 ? "+" : ""}{/each}</span
		>
	</div>
{/if}
<div class="year" class:mini={!openDay} bind:this={grid}>
	{#each months as m, i (i)}
		<div class="month" style:--delay={i * 55 + "ms"}>
			<small>{m.name}</small>
			{#each m.days as day, index (day.key)}
				{#if openDay}
					<button
						class="plain"
						style:grid-column={index ? undefined : m.start}
						data-n={Math.min(4, day.count)}
						disabled={!day.count}
						title={day.label}
						aria-label={day.label}
						tabindex={(focusDay || s.first.day) === day.key ? 0 : -1}
						onkeydown={move}
						onfocus={() => (focusDay = day.key)}
						onclick={() => openDay?.(day.key)}
					></button>
				{:else}
					<i
						style:grid-column={index ? undefined : m.start}
						data-n={Math.min(4, day.count)}
					></i>
				{/if}
			{/each}
		</div>
	{/each}
</div>

<style>
	.legend,
	.legend span {
		display: flex;
		align-items: center;
		gap: 6px;
		flex-wrap: wrap;
		font-size: 13px;
	}
	.legend {
		margin: 28px 0 12px;
		justify-content: space-between;
	}
	.legend i {
		width: 12px;
		margin-left: 4px;
	}
	.year {
		display: grid;
		grid-template-columns: repeat(12, minmax(0, 1fr));
		gap: 12px;
	}
	.month {
		display: grid;
		grid-template-columns: repeat(7, minmax(0, 1fr));
		align-content: start;
		gap: 2px;
	}
	small {
		grid-column: 1/-1;
		text-transform: uppercase;
		letter-spacing: 1px;
		font-weight: bold;
		font-size: 11px;
		margin-bottom: 5px;
	}
	[data-n] {
		display: block;
		aspect-ratio: 1;
		border-radius: 20%;
		width: 100%;
		padding: 0;
		background: var(--bg-color-accent);
		opacity: 1;
	}
	[data-n="1"] {
		background: color-mix(in srgb, var(--glow) 70%, var(--base));
	}
	[data-n="2"] {
		background: var(--glow);
	}
	[data-n="3"] {
		background: color-mix(in srgb, var(--glow), var(--pop));
	}
	[data-n="4"] {
		background: var(--pop);
		outline: 1px solid var(--glow);
	}
	button:disabled {
		cursor: default;
	}
	button:enabled:is(:hover, :focus-visible) {
		outline: 2px solid var(--text-color);
		transform: scale(1.35);
		z-index: 1;
	}
	@media (max-width: 1020px) {
		.year {
			grid-template-columns: repeat(6, 1fr);
		}
	}
	@media (max-width: 600px) {
		.year {
			grid-template-columns: repeat(3, 1fr);
			gap: 10px 15px;
		}
	}
	.year.mini {
		grid-template-columns: repeat(4, 1fr);
		gap: 8px;
		width: min(100%, 37dvh);
		margin: auto;
	}
	.mini small {
		font-size: 9px;
		margin: 0;
	}
	.mini [data-n="0"] {
		background: #ffffff1a;
	}
	.mini [data-n="1"] {
		background: color-mix(in srgb, var(--pop) 38%, var(--base));
	}
	.mini [data-n="2"] {
		background: color-mix(in srgb, var(--pop) 60%, var(--base));
	}
	.mini [data-n="3"] {
		background: color-mix(in srgb, var(--pop) 80%, var(--base));
	}
	@media (prefers-reduced-motion: no-preference) {
		.mini .month {
			animation: light 0.45s var(--delay) both;
		}
	}
	@keyframes light {
		from {
			opacity: 0;
			transform: translateY(14px) scale(0.8);
		}
	}
</style>
