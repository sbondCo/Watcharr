<script lang="ts">
	import Modal from "@/lib/Modal.svelte";
	import { req } from "@/lib/util/api";
	import { ReqerError } from "@/lib/util/fetch";
	import { notify } from "@/lib/util/notify";
	import type { ApiKey } from "@/types";
	import { onMount } from "svelte";

	interface Props {
		apiKey: ApiKey;
		onRemoved: () => void;
		onClose: () => void;
	}

	let { apiKey, onRemoved, onClose }: Props = $props();

	let error = $state("");
	let removeDisabled = $state(false);

	async function removeKey() {
		removeDisabled = true;
		const nid = notify({ text: "Removing Key", type: "loading" });
		try {
			await req.delete(`/apikey/${apiKey.id}`);
			notify({ id: nid, text: "Key Removed!", type: "success" });
			onRemoved();
			onClose();
		} catch (err) {
			console.error("removeKey: Failed!", err);
			notify({ id: nid, text: "Failed!", type: "error", time: 1 });
			error = ReqerError.getMsg(err, "Failed To Remove!");
		}
		removeDisabled = false;
	}

	onMount(() => {
		// Sort of prevent accidental clickage, wait 3s after opening modal
		// before enabling remove btn.
		removeDisabled = true;
		setTimeout(() => {
			removeDisabled = false;
		}, 3000);
	});
</script>

<Modal
	title="Remove API Key"
	desc={`Are you sure you want to remove "${apiKey.name}"? Apps using it will stop working.`}
	maxWidth="500px"
	{onClose}
	{error}
>
	<button
		class="remove-key-btn"
		onclick={() => removeKey()}
		disabled={removeDisabled}
	>
		Yes, remove key (unrecoverable)
	</button>
</Modal>

<style lang="scss">
	.remove-key-btn {
		width: max-content;
		margin-left: auto;

		&:hover {
			color: $error;
		}
	}
</style>
