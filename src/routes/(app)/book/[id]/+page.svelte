<script lang="ts">
	import PersonPoster from "@/lib/poster/PersonPoster.svelte";
	import Spinner from "@/lib/Spinner.svelte";
	import HorizontalList from "@/lib/HorizontalList.svelte";
	import { req, updateWatched } from "@/lib/util/api";
	import { type Media, type WatchedStatus } from "@/types";
	import Title from "@/lib/content/Title.svelte";
	import ProvidersList from "@/lib/content/ProvidersList.svelte";
	import Icon from "@/lib/Icon.svelte";
	import SimilarContent from "@/lib/content/SimilarContent.svelte";
	import Error from "@/lib/Error.svelte";
	import FollowedThoughts from "@/lib/content/FollowedThoughts.svelte";
	import tooltip from "@/lib/actions/tooltip.js";
	import AddToTagButton from "@/lib/tag/AddToTagButton.svelte";
	import PageBackdrop from "@/lib/generic/PageBackdrop.svelte";
	import MyReview from "@/lib/content/MyReview.svelte";
	import PosterImage from "@/lib/content/PosterImage.svelte";
	import WatchedDeleteBtn from "@/lib/content/WatchedDeleteBtn.svelte";
	import Genres from "@/lib/content/Genres.svelte";
	import ExpandableText from "@/lib/content/ExpandableText.svelte";
	import { activityRemovedHook } from "@/lib/activity/activity";
	import Activity from "@/lib/activity/Activity.svelte";

	let { data } = $props();

	let book: Media | undefined = $state();
	let pageError: unknown | undefined = $state();
	let coverSrc: string | undefined = $derived.by(() => {
		const base = "https://covers.openlibrary.org/w/id/";
		if (book?.extPosterPath) {
			return base + book.extPosterPath + "-L.jpg";
		}
	});

	$effect(() => {
		(async () => {
			try {
				book = undefined;
				pageError = undefined;
				if (!data.bookId) {
					return;
				}
				book = await req.get<Media>(`/book/${data.bookId}`);
			} catch (err) {
				book = undefined;
				pageError = err;
			}
		})();
	});

	async function contentChanged(
		newStatus?: WatchedStatus,
		newRating?: number,
		newThoughts?: string,
		pinned?: boolean,
	): Promise<boolean> {
		try {
			if (!data.bookId) {
				console.error("contentChanged: no bookId");
				return false;
			}
			if (!book) {
				console.error("contentChanged: no book");
				return false;
			}
			book.watched = await updateWatched(book.watched, {
				contentId: data.bookId,
				contentType: "book",
				status: newStatus,
				rating: newRating,
				thoughts: newThoughts,
				pinned: pinned,
			});
			return true;
		} catch {
			return false;
		}
	}
</script>

<svelte:head>
	<title>{book?.name ? `${book.name} - ` : ""}Book</title>
</svelte:head>

{#if pageError}
	<Error pretty="Failed to load book!" error={pageError} />
{:else if !book}
	<Spinner />
{:else if Object.keys(book).length > 0}
	{#if coverSrc}
		<PageBackdrop src={coverSrc} coverUpBadBackdrop={true} />
	{/if}
	<div>
		<div class="content">
			<div class="details-wrap">
				<div class="details-container">
					{#if coverSrc}
						<PosterImage src={coverSrc} />
					{/if}

					<div class="details">
						<Title
							title={book.name}
							homepage={book.homepage}
							releaseDate={book.releaseDate
								? new Date(book.releaseDate)
								: undefined}
							voteAverage={book.rating}
							voteCount={book.ratingCount}
						/>

						<span class="quick-info">
							{#if book.authors && book.authors.length === 1}
								{@const a = book.authors[0]}
								<a
									href={`https://openlibrary.org/authors/${a.id}`}
									rel="external"
									target="_blank"
								>
									{a.name}
								</a>
							{/if}

							<Genres genres={book.genres} />
						</span>

						<ExpandableText text={book.summary} style="margin-bottom: 18px;" />

						<div class="btns">
							{#if book.watched}
								<div class="other-side">
									<AddToTagButton watchedItem={book.watched} />
									<button
										onclick={() => {
											if (book?.watched?.pinned) {
												contentChanged(undefined, undefined, undefined, false);
											} else {
												contentChanged(undefined, undefined, undefined, true);
											}
										}}
										use:tooltip={{
											text: `${book.watched?.pinned ? "Unpin from" : "Pin to"} top of list`,
											pos: "bot",
										}}
									>
										<Icon i={book.watched?.pinned ? "unpin" : "pin"} wh={19} />
									</button>
									<WatchedDeleteBtn
										watchedId={book.watched.id}
										mediaName={book.name}
										onDelete={() => {
											if (book) {
												book.watched = undefined;
											}
										}}
									/>
								</div>
							{/if}
						</div>

						<ProvidersList
							providers={book.providers}
							fullListLink={book.homepage}
							fullListLinkText="OpenLibrary"
						/>
					</div>
				</div>
			</div>

			<MyReview
				watched={book.watched}
				type="book"
				contentTitle={book.name}
				onRatingChanged={(n) => contentChanged(undefined, n)}
				onStatusChanged={(n) => contentChanged(n)}
				onThoughtsChanged={(newThoughts) => {
					return contentChanged(undefined, undefined, newThoughts);
				}}
			/>
		</div>

		<div class="page">
			{#if data.bookId}
				<FollowedThoughts mediaType="book" mediaId={data.bookId} />
			{/if}

			{#if book.authors?.length > 0}
				<HorizontalList title="Authors">
					{#each book.authors as author (author.id)}
						<PersonPoster
							id={author.id}
							name={author.name}
							path={undefined}
							zoomOnHover={false}
							useOpenLibrary={true}
						/>
					{/each}
				</HorizontalList>
			{/if}

			{#if book.similar}
				<SimilarContent similar={book.similar} />
			{/if}

			{#if book.watched}
				<Activity
					activity={book.watched.activity}
					type="book"
					onRemoved={(a) => activityRemovedHook(book?.watched, a)}
				/>
			{/if}
		</div>
	</div>
{:else}
	Book not found
{/if}

<style lang="scss">
	@use "../../../../lib/content/page.scss";

	.content {
		position: relative;
		color: white;

		.details-container .details {
			.quick-info {
				display: flex;
				gap: 10px;
				margin-bottom: 8px;

				a {
					color: white;
				}
			}

			.btns {
				display: flex;
				flex-flow: row;
				flex-wrap: wrap;
				gap: 8px;
				margin-top: auto;

				a.btn,
				button {
					max-width: fit-content;
					overflow: hidden;
					animation: 50ms cubic-bezier(0.86, 0, 0.07, 1) forwards otherbtn;
					white-space: nowrap;
					gap: 6px;
					justify-content: flex-start;
					font-size: 14px;

					@keyframes otherbtn {
						from {
							width: 0px;
						}
						to {
							width: 100%;
						}
					}
				}

				.other-side {
					display: flex;
					flex-flow: row;
					gap: 8px;

					@media screen and (min-width: 900px) {
						margin-left: auto;
					}
				}
			}
		}
	}

	.page {
		display: flex;
		flex-flow: column;
		align-items: center;
		margin-left: auto;
		margin-right: auto;
		gap: 30px;
		padding: 20px 50px;
		max-width: 1200px;

		@media screen and (max-width: 500px) {
			padding: 20px;
		}
	}

	.creators {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 35px;
		margin: 10px 60px;

		div {
			display: flex;
			flex-flow: column;
			min-width: 150px;

			span:first-child {
				font-weight: bold;
			}
		}
	}
</style>
