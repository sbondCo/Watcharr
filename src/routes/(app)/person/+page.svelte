<script lang="ts">
	import Error from "@/lib/Error.svelte";
	import Poster from "@/lib/poster/Poster.svelte";
	import PosterList from "@/lib/poster/PosterList.svelte";
	import Spinner from "@/lib/Spinner.svelte";
	import DropDown from "@/lib/DropDown.svelte";
	import type {
		Media,
		PersonCreditsResponse,
		PersonDetailsResponse,
	} from "@/types";
	import { req } from "@/lib/util/api.js";
	import Checkbox from "@/lib/Checkbox.svelte";
	import Icon from "@/lib/Icon.svelte";
	import PageBackdrop from "@/lib/generic/PageBackdrop.svelte";
	import ExpandableText from "@/lib/content/ExpandableText.svelte";
	import CountBadge from "@/lib/generic/CountBadge.svelte";
	import Title from "@/lib/content/Title.svelte";
	import DetailInfo, {
		type DetailInfoItem,
	} from "@/lib/content/DetailInfo.svelte";
	import PageTopCtr from "@/lib/content/PageTopCtr.svelte";
	import { page } from "$app/state";
	import { PersonFrom } from "./types.js";
	import type { ComponentProps } from "svelte";

	let pFrom: PersonFrom = $derived.by(() => {
		const v = page.url.searchParams.get("from");
		switch (v) {
			case PersonFrom.OL:
				return PersonFrom.OL;
			default:
				return PersonFrom.TMDB;
		}
	});

	let pId: string | undefined = $derived.by(() => {
		const v = page.url.searchParams.get("id");
		if (!v) {
			return;
		}
		return v;
	});

	let person: PersonDetailsResponse | undefined = $state();
	let pageError: unknown | undefined = $state();
	let sortOption = $state("Vote count");
	let onMyListFilter = $state(false);
	let activeCreditType: string | undefined = $state();

	let credits: PersonCreditsResponse | undefined = $state();
	let creditsError: unknown | undefined = $state();

	const detailInfos = $derived.by(() => {
		if (!person) {
			return [];
		}
		const inf: DetailInfoItem[] = [
			{
				title: "Department",
				value: person.knownForDepartment,
			},
			{
				title: "Born In",
				value: person.placeOfBirth,
			},
			{
				title: "Born On",
				value: person.birthday
					? new Date(Date.parse(person.birthday))
					: undefined,
			},
			{
				title: "Died On",
				value: person.deathday
					? new Date(Date.parse(person.deathday))
					: undefined,
			},
			{
				title: "Age",
				value: person.age ? `${person.age} Years` : undefined,
			},
			{
				title: "Known Credits",
				value: person.knownCredits,
			},
		];

		if (person.firstKnownCredit) {
			const fkc = person.firstKnownCredit;
			inf.push({
				title: "First Credit",
				value: new Date(Date.parse(fkc.date)),
				tooltip: `When they were ${fkc.age}!`,
				link: `/${fkc.type}/${fkc.id}`,
			});
		}

		return inf;
	});

	const posterSrc: string | undefined = $derived.by(() => {
		if (!person || !person.extPosterPath) {
			return;
		}
		if (pFrom === PersonFrom.OL) {
			return `https://covers.openlibrary.org/a/id/${person.extPosterPath}-L.jpg`;
		}
		return "https://image.tmdb.org/t/p/w500" + person.extPosterPath;
	});

	const backdropProps: ComponentProps<typeof PageBackdrop> | undefined =
		$derived.by(() => {
			if (!credits?.credits || credits.credits.length <= 0) {
				return;
			}

			// Find first credit with something we can show in backdrop.
			// This was just added because we don't have backdrops from
			// OpenLibrary, but might as well have the redundancy for everything
			// even though tmdb always has some type of backdrop, but anyways..
			let srcPath: string | undefined;
			let posterPathUsed = false;
			for (let i = 0; i < credits.credits.length; i++) {
				const c = credits.credits[i];
				if (c.extBackdropPath) {
					srcPath = c.extBackdropPath;
					break;
				}
				if (c.extPosterPath) {
					srcPath = c.extPosterPath;
					posterPathUsed = true;
					break;
				}
			}
			if (!srcPath) {
				return;
			}

			if (pFrom === PersonFrom.OL) {
				return {
					src: "https://covers.openlibrary.org/w/id/" + srcPath + "-L.jpg",
					coverUpBadBackdrop: posterPathUsed,
				};
			}
			return {
				src:
					"https://www.themoviedb.org/t/p/w1920_and_h800_multi_faces" + srcPath,
				coverUpBadBackdrop: posterPathUsed,
			};
		});

	$effect(() => {
		if (pId) {
			fetchPersonData();
		}
	});

	$effect(() => {
		if (sortOption && credits) {
			sortCredits(sortOption);
		}
	});

	async function fetchPersonData() {
		try {
			person = undefined;
			pageError = undefined;
			if (!pId) {
				return;
			}
			person = await getPerson(pId);
			activeCreditType = person.knownForDepartment;
			getCredits(activeCreditType);
		} catch (err) {
			person = undefined;
			pageError = err;
		}
	}

	async function getPerson(id: string) {
		if (pFrom === PersonFrom.OL) {
			return await req.get<PersonDetailsResponse>(`/book/author/${id}`);
		}
		return await req.get<PersonDetailsResponse>(`/content/person/${id}`);
	}

	async function getCredits(type?: string) {
		try {
			console.log("getCredits: type:", type);
			credits = undefined;
			creditsError = undefined;
			if (pFrom === PersonFrom.OL) {
				credits = await req.get<PersonCreditsResponse>(
					`/book/author/${pId}/works`,
				);
			} else {
				credits = await req.get<PersonCreditsResponse>(
					`/content/person/${pId}/credits`,
					{
						params: {
							type: type,
						},
					},
				);
				credits.credits = credits.credits?.filter(
					(v, i, a) => a.findIndex((t) => t.ids.tmdb === v.ids.tmdb) === i,
				); // remove duplicate entries. If an actor has multiple roles in a single movie, it would otherwise show up multiple times
			}
			sortCredits(sortOption);
		} catch (err) {
			credits = undefined;
			creditsError = err;
		}
	}

	function newestOldestSort(
		a: Media,
		b: Media,
		/**
		 * 0 = Newest,
		 * 1 = Oldest
		 */
		n: 0 | 1,
	) {
		// Assume missing release date means future release (TBD)
		if (!a.releaseDate && !b.releaseDate) {
			// Both releases have no date, return as equals
			// here to avoid an infinite loop.
			return 0;
		}
		if (!a.releaseDate && !a.releaseDate) return n === 0 ? -1 : 1;
		if (!b.releaseDate && !b.releaseDate) return n === 0 ? 1 : -1;

		const dateA = new Date(a.releaseDate).valueOf();
		const dateB = new Date(b.releaseDate).valueOf();

		if (n === 0) {
			return dateB - dateA;
		} else {
			return dateA - dateB;
		}
	}

	/**
	 * NOTE: We should probably be moving sorting to server at some point.
	 */
	function sortCredits(sortOption: string) {
		if (!credits || !credits.credits) return;
		// Not supported for OL.
		if (pFrom === PersonFrom.OL) return;
		switch (sortOption) {
			case "Vote count":
				credits.credits.sort(
					(a, b) => (b.ratingCount ?? 0) - (a.ratingCount ?? 0),
				);
				break;
			case "Newest":
				credits.credits.sort((a, b) => newestOldestSort(a, b, 0));
				break;
			case "Oldest":
				credits.credits.sort((a, b) => newestOldestSort(a, b, 1));
				break;
		}
		credits.credits = credits.credits;
	}
</script>

<svelte:head>
	<title>{person?.name ? `${person.name} - ` : ""}Person</title>
</svelte:head>

<div>
	{#if pageError}
		<Error pretty="Failed to load person!" error={pageError} />
	{:else if !person}
		<Spinner />
	{:else if Object.keys(person).length > 0}
		{@const p = person}

		{#if backdropProps}
			<PageBackdrop {...backdropProps} />
		{/if}

		<PageTopCtr {posterSrc}>
			{#snippet details()}
				<Title title={p.name} homepage={p.homepage} voteDisabled />

				<ExpandableText title="Biography" text={p.biography} />

				<div style="margin-top: 10px;">
					<DetailInfo infos={detailInfos} />
				</div>
			{/snippet}
		</PageTopCtr>

		{#if creditsError}
			<Error
				pretty="Failed to load credits!"
				error={creditsError}
				onRetry={() => {
					getCredits(activeCreditType);
				}}
			/>
		{:else if !credits}
			<Spinner />
		{:else if credits}
			{#if credits?.credits && credits?.credits?.length > 0}
				<div class="control-bar">
					<div class="title">
						<h2>{pFrom === PersonFrom.OL ? "Works" : "Credits"}</h2>
						<CountBadge count={credits.credits.length} />
					</div>
					<div class="listFilter">
						<span>On my list</span>
						<Checkbox name="On my list" bind:value={onMyListFilter} />
					</div>
					{#if pFrom != PersonFrom.OL}
						{#if person.creditTypes && person.creditTypes.length > 0}
							<DropDown
								bind:active={
									() => activeCreditType,
									(t) => {
										activeCreditType = t;
										getCredits(t);
									}
								}
								placeholder="Credit Type"
								options={person.creditTypes}
								isDropDownItem={false}
								showActiveElementsInOptions={true}
								// min-width so when a small entry like "Art" is
								// selected, the dropdown box doesn't become too
								// small for other options text and cause
								// overflowing.
								minWidth="100px"
							/>
						{/if}
						<DropDown
							bind:active={sortOption}
							placeholder="Vote count"
							options={["Vote count", "Newest", "Oldest"]}
							isDropDownItem={false}
							showActiveElementsInOptions={true}
						/>
					{/if}
				</div>
				<div class="page">
					<PosterList>
						{#each credits.credits as c, i (`${i}-${c.ids.tmdb}`)}
							<Poster
								media={c}
								bind:watched={credits.credits[i].watched}
								fluidSize
								hideIfNotOnList={onMyListFilter}
							/>
						{/each}
					</PosterList>
				</div>
			{:else}
				<div class="no-credits-message">
					<Icon i="star" wh={80} />
					<h2 class="norm">We found no credits!</h2>
					<h4 class="norm">It seems that this person has no credits.</h4>
				</div>
			{/if}
		{/if}
	{:else}
		<Error error="Person not found" pretty="Person not found" />
	{/if}
</div>

<style lang="scss">
	.control-bar {
		align-items: center;
		display: flex;
		flex-wrap: wrap;
		gap: 20px;
		margin: 0 auto;
		padding-left: 20px;
		padding-right: 20px;
		width: 100%;
		/* Same as in PosterList */
		max-width: 1200px;

		.title {
			display: flex;
			flex-flow: row;
			gap: 10px;
			align-items: center;
			margin-right: auto;
		}

		.listFilter {
			display: flex;
			align-items: center;
			gap: 8px;
		}
	}

	.page {
		display: flex;
		flex-flow: column;
		align-items: center;
		gap: 30px;
		padding: 10px 0px;
	}

	.no-credits-message {
		display: flex;
		flex-flow: column;
		gap: 5px;
		align-items: center;
		margin-top: 20px;

		h2 {
			margin-top: 10px;
		}

		h4 {
			font-weight: normal;
		}
	}
</style>
