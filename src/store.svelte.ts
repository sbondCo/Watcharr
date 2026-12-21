import {
	Sorts,
	type Filters,
	type Follow,
	type ImportedList,
	type PrivateUser,
	type ServerFeatures,
	type Tag,
	type Theme,
	type UserSettings,
	type WLDetailedViewOption,
} from "./types";
import { notify, type Notification } from "./lib/util/notify";
import { browser } from "$app/environment";
import { toggleTheme } from "./lib/util/theme";

type ActiveSort = [Sorts, string | undefined] | [];

export const defaultSort: ActiveSort = [Sorts.DateAdded, "DOWN"];

export type WatchedListMode = "all" | "tv" | "movie" | "book";

const singleTypeModes: WatchedListMode[] = ["tv", "movie", "book"];

/** Type filter array for a given view mode. */
export function typeForMode(mode: WatchedListMode): string[] {
	return mode === "all" ? [] : [mode];
}

/**
 * Derive the current view mode from a type filter, or undefined when the
 * type filter is a combination that no single mode represents.
 */
function modeOf(type: string[] | undefined): WatchedListMode | undefined {
	if (!type?.length) return "all";
	const mode = type[0] as WatchedListMode;
	if (type.length === 1 && singleTypeModes.includes(mode)) return mode;
	return undefined;
}

interface Store {
	userInfo: PrivateUser | undefined;
	userSettings: UserSettings | undefined;
	notifications: Notification[];
	activeSort: ActiveSort;
	activeFilters: Filters;
	// Remembered status filter and sort per watched-list view mode (all/tv/movie/book),
	// so switching between shows and movies keeps each mode's own filters & sort.
	filterModes: Record<string, string[]>;
	sortModes: Record<string, ActiveSort>;
	sortAndFiltersForQueryParams: object;
	appTheme: Theme;
	importedList:
		| {
				data: string;
				type:
					| "text-list"
					| "tmdb"
					| "movary"
					| "watcharr"
					| "myanimelist"
					| "ryot"
					| "todomovies"
					| "imdb";
		  }
		| undefined;
	parsedImportedList: ImportedList[] | undefined;
	searchQuery: string;
	serverFeatures: ServerFeatures | undefined;
	follows: Follow[];
	wlDetailedView: WLDetailedViewOption[];
	tags: Tag[];
}

/**
 * This is our actual (private) store.
 */
const _store: Store = $state({
	notifications: [],
	activeSort: defaultSort,
	activeFilters: { type: [], status: [], meta: {} },
	filterModes: { all: [], tv: [], movie: [], book: [] },
	sortModes: {
		all: defaultSort,
		tv: defaultSort,
		movie: defaultSort,
		book: defaultSort,
	},
	appTheme: "system",
	sortAndFiltersForQueryParams: {},
	importedList: undefined,
	parsedImportedList: undefined,
	searchQuery: "",
	userInfo: undefined,
	userSettings: undefined,
	serverFeatures: undefined,
	follows: [],
	wlDetailedView: [],
	tags: [],
});

const updateSortAndFiltersForQueryParams = () => {
	try {
		const qp: Record<string, string> = {};
		if (store.activeSort?.length === 2) {
			qp.sort = store.activeSort[0];
			qp.sortDir = store.activeSort[1] === "UP" ? "asc" : "desc";
		}
		if (store.activeFilters) {
			const t = store.activeFilters?.type?.join(",");
			if (t) {
				qp["type"] = t;
			}
			const s = store.activeFilters?.status?.join(",");
			if (s) {
				qp["status"] = s;
			}
			// TriSwitch filters need explicit `false` check as to not count
			// `undefined` (unset).
			const meta = store.activeFilters.meta;
			if (meta.thoughts) {
				qp["thoughts"] = "1";
			} else if (meta.thoughts === false) {
				qp["thoughts"] = "0";
			}
			if (meta.rated) {
				qp["rated"] = "1";
			} else if (meta.rated === false) {
				qp["rated"] = "0";
			}
		}
		_store.sortAndFiltersForQueryParams = qp;
	} catch (err) {
		console.error("updateSortAndFiltersForQueryParams: Failed!", err);
		_store.sortAndFiltersForQueryParams = {};
	}
};

/**
 * Expose store to app through getters/setters
 * to control what can and can't be accessed.
 * With setters we can easily and more reliably
 * save certain properties to localStorage when
 * they are updated.
 */
export const store = {
	get notifications() {
		return _store.notifications;
	},
	set notifications(v) {
		_store.notifications = v;
	},
	get activeSort() {
		return _store.activeSort;
	},
	set activeSort(v) {
		_store.activeSort = v;
		localStorage.setItem("activeFilter", JSON.stringify(v));
		// Remember this mode's sort so switching modes restores it.
		const mode = modeOf(_store.activeFilters?.type);
		if (mode) {
			_store.sortModes[mode] = v;
			localStorage.setItem("sortModes", JSON.stringify(_store.sortModes));
		}
		console.debug("Store: Saved activeSort:", v);
		updateSortAndFiltersForQueryParams();
	},
	get activeFilters() {
		return _store.activeFilters;
	},
	get hasActiveFilters(): boolean {
		return (
			this.activeFilters &&
			(this.activeFilters.status?.length > 0 ||
				this.activeFilters.type?.length > 0 ||
				Object.keys(this.activeFilters.meta).length > 0)
		);
	},
	set activeFilters(v) {
		_store.activeFilters = v;
		localStorage.setItem("activeFilterReal", JSON.stringify(v));
		// Remember this mode's status filter so switching modes restores it.
		const mode = modeOf(v?.type);
		if (mode) {
			_store.filterModes[mode] = v?.status ?? [];
			localStorage.setItem("filterModes", JSON.stringify(_store.filterModes));
		}
		console.debug("Store: Saved activeFilters:", v);
		updateSortAndFiltersForQueryParams();
	},
	get filterModes() {
		return _store.filterModes;
	},
	get sortModes() {
		return _store.sortModes;
	},
	/**
	 * Return our `activeSort` and `activeFilters` in an object
	 * that is in the correct format for our get watched page
	 * http requests.
	 */
	get sortAndFiltersForQueryParams() {
		return _store.sortAndFiltersForQueryParams;
	},
	get appTheme() {
		return _store.appTheme;
	},
	/**
	 * Only set appTheme through toggleTheme() helper.
	 */
	set appTheme(v) {
		_store.appTheme = v;
		localStorage.setItem("theme", v);
		console.debug("Store: Saved appTheme:", v);
	},
	get importedList() {
		return _store.importedList;
	},
	set importedList(v) {
		_store.importedList = v;
	},
	get parsedImportedList() {
		return _store.parsedImportedList;
	},
	set parsedImportedList(v) {
		_store.parsedImportedList = v;
	},
	get searchQuery() {
		return _store.searchQuery;
	},
	set searchQuery(v) {
		_store.searchQuery = v;
	},
	get userInfo() {
		return _store.userInfo;
	},
	set userInfo(v) {
		_store.userInfo = v;
	},
	get userSettings() {
		return _store.userSettings;
	},
	set userSettings(v) {
		_store.userSettings = v;
	},
	get serverFeatures() {
		return _store.serverFeatures;
	},
	set serverFeatures(v) {
		_store.serverFeatures = v;
	},
	get follows() {
		return _store.follows;
	},
	set follows(v) {
		_store.follows = v;
	},
	get wlDetailedView() {
		return _store.wlDetailedView;
	},
	set wlDetailedView(v) {
		_store.wlDetailedView = v;
		if (v) {
			localStorage.setItem(
				"wlDetailedView",
				JSON.stringify(store.wlDetailedView),
			);
			console.debug("Store: Saved wlDetailedView:", v);
		} else {
			localStorage.removeItem("wlDetailedView");
			console.debug("Store: Removed wlDetailedView");
		}
	},
	get tags() {
		return _store.tags;
	},
	set tags(v) {
		_store.tags = v;
	},
};

/**
 * Reset everything in `store` back to default values.
 */
export const clearAllStores = () => {
	store.notifications = [];
	store.activeSort = defaultSort;
	store.appTheme = "system";
	store.importedList = undefined;
	store.parsedImportedList = undefined;
	store.searchQuery = "";
	store.userInfo = undefined;
	store.userSettings = undefined;
	store.serverFeatures = undefined;
	store.follows = [];
	store.wlDetailedView = [];
	store.tags = [];
	clearActiveFilters();
};

export const clearActiveFilters = () => {
	store.activeFilters = { type: [], status: [], meta: {} };
};

/**
 * Switch the watched-list view mode (all/tv/movie/book), restoring the status
 * filter and sort last used in that mode.
 */
export const setWatchedListMode = (mode: WatchedListMode) => {
	store.activeFilters = {
		...store.activeFilters,
		type: typeForMode(mode),
		status: store.filterModes[mode] ?? [],
	};
	store.activeSort = store.sortModes[mode] ?? defaultSort;
};

if (browser) {
	rehydrateStore();
}

/**
 * Restore state from localStorage and apply values into our `store`.
 * Rehydrates directly into `_store` (the real store)
 * to avoid the setters that would trigger a save right
 * after rehydrate.
 */
function rehydrateStore() {
	console.info("rehydrateStore: Running..");

	rehydrateStoreActiveSort();
	rehydrateStoreActiveFilters();
	rehydrateStoreModes();
	// After restoring activeSort and activeFilter, set
	// an initial value for our related query param state.
	updateSortAndFiltersForQueryParams();

	rehydrateStoreTheme();

	rehydrateStoreDetailedView();

	console.info("rehydrateStore: Done.");
}

function rehydrateStoreActiveSort() {
	try {
		const raf = localStorage.getItem("activeFilter");
		if (!raf) {
			return;
		}
		_store.activeSort = JSON.parse(raf);
		console.debug("rehydrateStoreActiveSort: Restored:", raf);
	} catch (err) {
		console.error("rehydrateStoreActiveSort: Failed!", err);
		notify({
			type: "error",
			text: "Failed to restore ActiveSort!",
			time: 10000,
		});
	}
}

/**
 * Restore the status filter and sort remembered for each view mode.
 */
function rehydrateStoreModes() {
	try {
		const fm = localStorage.getItem("filterModes");
		if (fm) {
			_store.filterModes = {
				all: [],
				tv: [],
				movie: [],
				book: [],
				...JSON.parse(fm),
			};
		}
		const sm = localStorage.getItem("sortModes");
		if (sm) {
			_store.sortModes = {
				all: defaultSort,
				tv: defaultSort,
				movie: defaultSort,
				book: defaultSort,
				...JSON.parse(sm),
			};
		}
	} catch (err) {
		console.error("rehydrateStoreModes: Failed!", err);
	}
}

function rehydrateStoreActiveFilters() {
	try {
		const filters = localStorage.getItem("activeFilterReal");
		console.debug("rehydrateStoreActiveFilters: Read localStorage:", filters);
		if (!filters) {
			return;
		}
		const restored: unknown = JSON.parse(filters);
		console.debug("rehydrateStoreActiveFilters: Parsed:", restored);
		if (!restored || typeof restored != "object") {
			return;
		}
		// Restore type filter
		if (
			"type" in restored &&
			Array.isArray(restored.type) &&
			restored.type.length > 0
		) {
			store.activeFilters.type = restored.type;
		}
		// Restore status filter
		if (
			"status" in restored &&
			Array.isArray(restored.status) &&
			restored.status.length > 0
		) {
			store.activeFilters.status = restored.status;
		}
		// Restore meta filters
		if (
			"meta" in restored &&
			restored.meta &&
			typeof restored.meta === "object"
		) {
			store.activeFilters.meta = restored.meta;
		}
	} catch (err) {
		console.error("rehydrateStoreActiveFilters: Failed!", err);
		notify({
			type: "error",
			text: "Failed to restore ActiveFilters!",
			time: 10000,
		});
	}
}

function rehydrateStoreTheme() {
	try {
		const theme = localStorage.getItem("theme") as Theme;
		if (theme) {
			_store.appTheme = theme;
			toggleTheme(theme, false);
			console.debug("rehydrateStoreTheme: Restored:", theme);
		} else {
			const defTheme: Theme = "system";
			_store.appTheme = defTheme;
			toggleTheme(defTheme, false);
			console.debug(
				"rehydrateStoreTheme: From system default (wont save):",
				defTheme,
			);
		}
	} catch (err) {
		console.error("rehydrateStoreTheme: Failed!", err);
		notify({
			type: "error",
			text: "Failed to restore Theme!",
			time: 10000,
		});
	}
}

function rehydrateStoreDetailedView() {
	try {
		const wlDetailedViewR = localStorage.getItem("wlDetailedView");
		if (!wlDetailedViewR) {
			return;
		}
		_store.wlDetailedView = JSON.parse(wlDetailedViewR);
		console.debug(
			"rehydrateStore: Restored wlDetailedView:",
			$state.snapshot(store.wlDetailedView),
		);
	} catch (err) {
		console.error("rehydrateStoreDetailedView: Failed!", err);
		notify({
			type: "error",
			text: "Failed to restore DetailedView!",
			time: 10000,
		});
	}
}
