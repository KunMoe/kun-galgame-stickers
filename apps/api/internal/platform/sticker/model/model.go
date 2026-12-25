// Package model holds the vocabulary the sticker tables are written in. The
// row types themselves are generated from the schema: see repository/db.
package model

// Pack statuses. The literals in repository/queries are these numbers.
const (
	PackDraft     int16 = 0
	PackPublished int16 = 1
	PackHidden    int16 = 2
	PackRemoved   int16 = 3
)

const (
	RatingSFW  int16 = 0
	RatingNSFW int16 = 1
)

// MultilingualText is one text in several languages, keyed by locale. It is
// the shape of every jsonb column in the schema.
//
// The columns are NOT NULL, and a nil map is written as NULL, so a value on its
// way to the database must be at least an empty map.
type MultilingualText map[string]string

// NonEmpty drops the blank translations the seeded packs carry. The result is
// never nil: it goes out as {} rather than null.
func (t MultilingualText) NonEmpty() MultilingualText {
	out := make(MultilingualText, len(t))
	for locale, value := range t {
		if value != "" {
			out[locale] = value
		}
	}
	return out
}
