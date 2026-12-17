package openlibrary

import "strings"

// Get the OLID from a `key` (eg input `/works/OL45804W` -> output `OL45804W`).
// Could work with other things OL returns like `/type/work` or `/tags/OL169T`
// if we needed to look at those in the future.
func keyToOLID(k string) string {
	return k[strings.LastIndex(k, "/")+1:]
}
