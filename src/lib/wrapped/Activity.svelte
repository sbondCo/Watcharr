<script lang="ts">
	import YearGrid from "./YearGrid.svelte";
	import { dayKey, type Summary } from "./summary";
	import type { Translate } from "./presentation";
	let {
		summary: s,
		year,
		tr,
		locale,
		openDay,
		openMonth,
	}: {
		summary: Summary;
		year: number;
		tr: Translate;
		locale: string;
		openDay: (day: string) => void;
		openMonth: (n: number) => void;
	} = $props();
	let calendar = $state(false);
	let month = $state(0);
	const names = $derived(
		Array.from({ length: 12 }, (_, i) =>
			new Date(year, i, 1).toLocaleString(locale, { month: "short" }),
		),
	);
	const peak = $derived(s.months[s.peak]);
	const weekday = $derived(
		new Date(2023, 0, 1 + s.weekday).toLocaleString(locale, {
			weekday: "long",
		}),
	);
	const days = $derived(
		Array.from({ length: new Date(year, month + 1, 0).getDate() }, (_, i) =>
			dayKey(new Date(year, month, i + 1)),
		),
	);
	const first = $derived((new Date(year, month, 1).getDay() + 6) % 7);
</script>

<div class="head">
	<h2>{tr("Activity", "Actividad")}</h2>
	<button
		class="plain"
		onclick={() => {
			month = s.peak;
			calendar = !calendar;
		}}
		>{calendar
			? tr("All months", "Todos los meses")
			: tr("Calendar", "Calendario")}</button
	>
</div>
{#if calendar}
	<div class="months">
		{#each names as label, i (i)}<button
				class="plain"
				class:active={month === i}
				onclick={() => (month = i)}>{label}</button
			>{/each}
	</div>
	<div class="calendar">
		{#each [0, 1, 2, 3, 4, 5, 6] as i (i)}<small
				>{new Date(2023, 0, 2 + i).toLocaleString(locale, {
					weekday: "short",
				})}</small
			>{/each}
		{#each days as key, i (key)}
			{@const count = s.days.get(key)?.length || 0}
			<button
				class="plain"
				disabled={!count}
				style:grid-column={i ? undefined : first + 1}
				style:--intensity={count ? Math.min(20 + count * 12, 100) + "%" : "0%"}
				onclick={() => openDay(key)}
			>
				{i + 1}{#if count}<b>×{count}</b>{/if}
			</button>
		{/each}
	</div>
{:else}
	<div class="bars">
		{#each s.months as count, i (i)}
			<button
				class="plain"
				disabled={!count}
				class:peak={peak === count}
				onclick={() => openMonth(i)}
			>
				<b>{count}</b><span style:height={(count / peak) * 73 + "%"}
				></span>{names[i]}
			</button>
		{/each}
	</div>
{/if}
<YearGrid summary={s} {year} {locale} {tr} {openDay} />
<p>
	{tr(
		"Viewing entries · Select a month or day to explore.",
		"Registros de visionado · Elige un mes o un día para explorarlo.",
	)}
</p>
<div class="facts">
	<div>
		<strong>{s.streak}</strong>{tr("Days in a row", "Días seguidos")} · {tr(
			"until",
			"hasta el",
		)}
		{new Date(s.streakEnd + "T12:00").toLocaleDateString(locale, {
			month: "short",
			day: "numeric",
		})}
	</div>
	<div>
		<strong>{weekday}</strong>{tr(
			"Busiest weekday",
			"Día favorito de la semana",
		)} · {s.weekdays[s.weekday]}
		{tr("entries", "registros")}
	</div>
	<div>
		<strong>{Math.round((s.nights / s.count) * 100)}%</strong>{tr(
			"Logged from 8 pm to midnight",
			"Registros entre las 20:00 y las 24:00",
		)}
	</div>
</div>

<style>
	.head,
	.months,
	.bars,
	.facts {
		display: flex;
		align-items: center;
		gap: 10px;
		justify-content: space-between;
	}
	.head {
		margin-bottom: 16px;
	}
	h2 {
		font-weight: 400;
	}
	.head button,
	.months button {
		padding: 9px 13px;
		border-radius: 6px;
		background: var(--accent-color);
	}
	button.plain:enabled:hover,
	.months button.active {
		background: var(--text-color);
		color: var(--bg-color);
	}
	.bars {
		height: 200px;
		gap: 1%;
		align-items: stretch;
	}
	.bars button {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		justify-content: end;
		align-items: center;
		gap: 7px;
		border-radius: 8px;
		padding: 8px 0;
	}
	.bars span {
		width: 70%;
		background: var(--bg-color-accent);
		border-radius: 5px 5px 1px 1px;
		min-height: 2px;
	}
	.bars .peak span {
		background: var(--pop);
		outline: 1px solid var(--glow);
	}
	p {
		font-size: 13px;
		color: var(--text-color-accent);
		margin: 12px 0 22px;
	}
	.facts > div {
		flex: 1;
		align-self: stretch;
		background: var(--accent-color);
		border-radius: 10px;
		padding: 20px;
		font-size: 14px;
	}
	strong {
		font:
			400 27px Shrikhand,
			sans-serif;
		display: block;
		text-transform: capitalize;
	}
	.months {
		flex-wrap: wrap;
		gap: 4px;
	}
	.months button {
		flex: auto;
	}
	.calendar {
		display: grid;
		grid-template-columns: repeat(7, 1fr);
		gap: 5px;
		margin: 15px auto;
		text-align: center;
		max-width: 620px;
	}
	.calendar button {
		border-radius: 5px;
		padding: 10px 0;
		background: color-mix(
			in srgb,
			var(--pop) var(--intensity),
			var(--accent-color)
		);
		color: #161618;
	}
	:global(.theme-dark) .calendar button {
		color: white;
		background: color-mix(
			in srgb,
			var(--glow) var(--intensity),
			var(--accent-color)
		);
	}
	button:disabled {
		opacity: 0.52;
		cursor: default;
	}
	.calendar button:disabled {
		color: inherit;
	}
	.calendar b {
		display: block;
		font-size: 11px;
	}
	@media (max-width: 620px) {
		.facts {
			flex-direction: column;
		}
		.facts > div {
			padding: 12px 16px;
		}
		.bars button {
			font-size: 11px;
		}
		.bars {
			height: 165px;
		}
		.months button {
			width: 15%;
			padding: 8px 3px;
		}
	}
</style>
