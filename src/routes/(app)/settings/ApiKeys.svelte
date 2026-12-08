<script lang="ts">
	import Checkbox from "@/lib/Checkbox.svelte";
	import Error from "@/lib/Error.svelte";
	import Setting from "@/lib/settings/Setting.svelte";
	import Spinner from "@/lib/Spinner.svelte";
	import { req } from "@/lib/util/api";
	import { ReqerError } from "@/lib/util/fetch";
	import { toRelativeDate, userHasPermission } from "@/lib/util/helpers";
	import { notify } from "@/lib/util/notify";
	import { store } from "@/store.svelte";
	import { ApiKeyScope, UserPermission, type ApiKey } from "@/types";
	import { onMount } from "svelte";
	import RemoveApiKeyModal from "./RemoveApiKeyModal.svelte";

	let error: unknown | undefined = $state();
	let keys: ApiKey[] | undefined = $state();
	// Key the remove confirmation modal is open for.
	let keyToRemove: ApiKey | undefined = $state();
	let newName = $state("");
	// Scopes picked for the new key (ApiKeyScope flags).
	let newScopes = $state(0);
	let creating = $state(false);
	// Incremented to reset the scope toggles.
	let formResets = $state(0);

	// Admins can take away the permission to use api keys.
	let canUseKeys = $derived(
		userHasPermission(
			store.userInfo?.permissions ?? UserPermission.PERM_NONE,
			UserPermission.PERM_API_KEYS,
		),
	);
	let newAll = $derived((newScopes & ApiKeyScope.All) === ApiKeyScope.All);

	// Rows of the scope grid. A column is left empty when the
	// area doesn't support that action (yet).
	const scopeGrid: {
		area: string;
		read?: ApiKeyScope;
		add?: ApiKeyScope;
	}[] = [
		{
			area: "Watched list",
			read: ApiKeyScope.WatchedRead,
			add: ApiKeyScope.WatchedAdd,
		},
		{ area: "Tags", read: ApiKeyScope.TagRead },
		{ area: "Search", read: ApiKeyScope.Search },
	];

	function toggleScope(scope: ApiKeyScope, on: boolean) {
		// All already includes every other scope, so it replaces them.
		if (scope === ApiKeyScope.All) {
			newScopes = on ? ApiKeyScope.All : 0;
			return;
		}
		newScopes = on ? newScopes | scope : newScopes & ~scope;
	}

	// Readable summary of a key's scopes, eg "Watched list (read, add), Tags (read)".
	function scopeNames(scopes: ApiKeyScope) {
		if ((scopes & ApiKeyScope.All) === ApiKeyScope.All) return "All";
		const names = [];
		for (const row of scopeGrid) {
			const actions = [];
			if (row.read && scopes & row.read) actions.push("read");
			if (row.add && scopes & row.add) actions.push("add items");
			if (actions.length) names.push(`${row.area} (${actions.join(", ")})`);
		}
		return names.join(", ") || "None";
	}

	async function load() {
		error = undefined;
		keys = undefined;
		try {
			keys = await req.get<ApiKey[]>("/apikey");
		} catch (err) {
			error = err;
		}
	}

	async function create(ev: SubmitEvent) {
		ev.preventDefault();
		if (!newName.trim() || !newScopes) return;
		creating = true;
		const nid = notify({ text: "Creating key", type: "loading" });
		try {
			const k = await req.post<ApiKey>("/apikey", {
				name: newName.trim(),
				scopes: newScopes,
			});
			keys?.push(k);
			newName = "";
			newScopes = 0;
			formResets++;
			notify({ id: nid, text: "Key created", type: "success" });
		} catch (err) {
			notify({
				id: nid,
				text: ReqerError.getMsg(err, "Failed to create key"),
				type: "error",
			});
		}
		creating = false;
	}

	function copy(k: ApiKey) {
		navigator.clipboard
			.writeText(k.key)
			.then(() => notify({ text: "Copied key", type: "success" }))
			.catch((err) => {
				console.error("Failed to copy api key", err);
				notify({ text: "Failed to copy key", type: "error" });
			});
	}

	onMount(() => {
		load();
	});
</script>

<div class="api-keys">
	<p>
		Let other apps use your account. Send the key in the
		<code>Authorization</code> header as <code>ApiKey &lt;key&gt;</code>.
	</p>

	{#if canUseKeys}
		<!-- Recreated after a key is made, to clear the toggles. -->
		{#key formResets}
			<Setting
				title="All"
				desc="Everything API keys can do, now and in future. Keys can never change your password, settings or keys."
				row
			>
				<Checkbox
					name="API_KEY_SCOPE_ALL"
					value={newAll}
					toggled={(on) => toggleScope(ApiKeyScope.All, on)}
				/>
			</Setting>
			<table class="scope-grid">
				<thead>
					<tr>
						<th></th>
						<th>Read</th>
						<th>Add items</th>
					</tr>
				</thead>
				<tbody>
					{#each scopeGrid as row (row.area)}
						<tr>
							<td>{row.area}</td>
							{#each [row.read, row.add] as scope, i (i)}
								<td>
									{#if scope}
										<Checkbox
											name={`API_KEY_SCOPE_${scope}`}
											value={newAll || (newScopes & scope) === scope}
											disabled={newAll}
											toggled={(on) => toggleScope(scope, on)}
										/>
									{:else}
										<span class="na" title="Not supported yet">-</span>
									{/if}
								</td>
							{/each}
						</tr>
					{/each}
				</tbody>
			</table>
		{/key}
		<form onsubmit={create}>
			<input
				type="text"
				placeholder="Key name (what will use it?)"
				maxlength="100"
				bind:value={newName}
			/>
			<button type="submit" disabled={creating || !newName.trim() || !newScopes}
				>Create</button
			>
		</form>
	{:else}
		<p class="notice">
			Your admin has turned off API keys for your account. Your keys won't work
			until it's turned back on.
		</p>
	{/if}

	{#if error}
		<Error {error} pretty="Failed to get api keys!" />
	{:else if !keys}
		<Spinner />
	{:else}
		{#each keys as k (k.id)}
			<div class="key-ctr">
				<div class="title">
					<h4 class="norm">{k.name}</h4>
					<span>
						Created {toRelativeDate(new Date(k.createdAt))} · Last used {k.lastUsedAt
							? toRelativeDate(new Date(k.lastUsedAt))
							: "never"}
					</span>
					<span>Can: {scopeNames(k.scopes)}</span>
				</div>
				<div class="row">
					<input type="text" readonly value={k.key} aria-label="API key" />
					<button onclick={() => copy(k)}>Copy</button>
					<button onclick={() => (keyToRemove = k)}>Remove</button>
				</div>
			</div>
		{/each}
	{/if}
</div>

{#if keyToRemove}
	<RemoveApiKeyModal
		apiKey={keyToRemove}
		onRemoved={() => {
			const removedId = keyToRemove?.id;
			keys = keys?.filter((k) => k.id !== removedId);
		}}
		onClose={() => (keyToRemove = undefined)}
	/>
{/if}

<style lang="scss">
	.api-keys {
		display: flex;
		flex-flow: column;
		gap: 10px;

		p.notice {
			font-weight: bold;
		}

		table.scope-grid {
			font-size: 14px;

			th:not(:first-of-type),
			td:not(:first-of-type) {
				width: 90px;
				white-space: nowrap;
			}

			td {
				padding: 6px 15px;
			}

			.na {
				opacity: 0.5;
			}
		}

		p {
			font-size: 14px;
		}
	}

	form,
	.row {
		display: flex;
		flex-flow: row;
		gap: 8px;

		input {
			flex: 1 1 0;
			min-width: 0;
		}

		button {
			flex: 0 0 auto;
			width: auto;
		}
	}

	.key-ctr {
		display: flex;
		flex-flow: column;
		gap: 8px;
		border: 2px dashed $text-color;
		border-radius: 10px;
		padding: 15px;

		& > .title {
			display: flex;
			flex-flow: column;
			gap: 2px;

			h4 {
				overflow-wrap: anywhere;
			}

			span {
				font-size: 13px;
			}
		}

		input {
			font-family: monospace;
			font-size: 13px;
		}
	}
</style>
