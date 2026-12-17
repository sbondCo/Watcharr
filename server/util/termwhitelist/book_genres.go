package termwhitelist

import (
	"slices"
	"strings"
)

// "Subjects" in OpenLibrary are very broad, for where we want just the main
// "Genres" of a work, we pass through a whitelist of terms.
// We also remove duplicates, since there can be a lot of those (in same and
// different cases..).
// Doesn't necessarily need to only work with OpenLibrary, this is just the
// current use case.

// Took (nicely) from https://openlibrary.org/subjects
// Any extras can be added at bottom or under each category.
var bookGenreWhitelist = []string{
	"arts",
	"architecture",
	"art instruction",
	"art history",
	"dance",
	"design",
	"fashion",
	"film",
	"graphic design",
	"music",
	"music theory",
	"painting",
	"photography",
	"plays",

	"animals",
	"bears",
	"cats",
	"kittens",
	"dogs",
	"puppies",
	"foxes",

	"fiction",
	"fantasy",
	"historical fiction",
	"horror",
	"humor",
	"literature",
	"magic",
	"mystery and detective stories",
	"plays",
	"poetry",
	"romance",
	"science fiction",
	"short stories",
	"thriller",
	"young adult",
	"folklore",

	"science & mathematics",
	"biology",
	"chemistry",
	"mathematics",
	"physics",
	"programming",

	"business & finance",
	"management",
	"entrepreneurship",
	"business economics",
	"business success",
	"finance",

	"children's",
	"kids books",
	"stories in rhyme",
	"baby books",
	"bedtime books",
	"picture books",

	"history",
	"ancient civilization",
	"archaeology",
	"anthropology",
	"world war ii",
	"social life and customs",

	"health & wellness",
	"cooking",
	"cookbooks",
	"mental health",
	"exercise",
	"nutrition",
	"self-help",
	"hunger",

	"biography",
	"autobiographies",
	"history",
	"politics and government",
	"world war ii",
	"women",
	"kings and rulers",
	"composers",
	"artists",

	"social sciences",
	"anthropology",
	"religion",
	"political science",
	"psychology",

	"textbooks",
	"history",
	"mathematics",
	"geography",
	"psychology",
	"algebra",
	"education",
	"business & economics",
	"science",
	"chemistry",
	"english language",
	"physics",
	"computer science",
}

// Takes in subjects `s` and returns (de-duplicated) whitelisted genres.
func BookOnlyGenres(s []string) []string {
	var r []string

	for i := range s {
		vl := strings.ToLower(s[i])
		if !slices.Contains(bookGenreWhitelist, vl) {
			continue
		}
		if slices.Contains(r, vl) {
			continue
		}
		// We always append lower case variant, otherwise we could end up with
		// randomly cased response. The consumer can decide case.
		r = append(r, vl)
	}

	return r
}
