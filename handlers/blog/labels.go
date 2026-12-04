// Package blog holds what the blog handlers share: the interface labels per
// locale, link building for the localized routes, the category path of a post
// and the query cache store that counts hits and misses.
package blog

// Labels are the interface texts of the blog pages. English is the fallback;
// the Turkish map is deliberately small.
type Labels struct {
	Blog, BlogLead         string
	Home, Categories       string
	Search, SearchHint     string
	SearchLead, NoResults  string
	NewPost, EditPost      string
	Filter, Reset          string
	Title, Body, Slug      string
	Category, Status       string
	Locale, Views          string
	Published, Updated     string
	AnyStatus, AnyLocale   string
	AnyCategory, All       string
	TitleContains, NoPosts string
	Hashid, DecodedID      string
	Revisions, NoRevisions string
	Who, What, Old, New    string
	When, Guest            string
	Save, Cancel           string
	Language               string
	Depth, Ancestors       string
	Descendants, PostCount string
	Tree, TreeLead         string
	Type, Result           string
	QueryCache, CacheHit   string
	CacheMiss, CacheFlush  string
	Previous, Next         string
	Draft, PublishedStatus string
}

var english = Labels{
	Blog: "Blog", BlogLead: "Posts with sortable columns, filters from the query string, cached queries, a cross model search, nested categories, revisions and hashid URLs.",
	Home: "Home", Categories: "Categories",
	Search: "Search", SearchHint: "Search posts and categories",
	SearchLead: "One search over posts and categories. Every result carries the type of its model.",
	NoResults:  "Nothing found.",
	NewPost:    "New post", EditPost: "Edit post",
	Filter: "Filter", Reset: "Reset",
	Title: "Title", Body: "Body", Slug: "Slug",
	Category: "Category", Status: "Status",
	Locale: "Locale", Views: "Views",
	Published: "Published", Updated: "Updated",
	AnyStatus: "Any status", AnyLocale: "Any locale",
	AnyCategory: "Any category", All: "All",
	TitleContains: "Title contains", NoPosts: "No posts match these filters.",
	Hashid: "Hashid", DecodedID: "decodes to id",
	Revisions: "Revision history", NoRevisions: "No revisions yet. Edit the post to create one.",
	Who: "Who", What: "What", Old: "Old value", New: "New value",
	When: "When", Guest: "guest",
	Save: "Save", Cancel: "Cancel",
	Language: "Language",
	Depth:    "Depth", Ancestors: "Ancestors",
	Descendants: "Descendants", PostCount: "Posts",
	Tree: "Category tree", TreeLead: "A nested set: every row knows its depth, its ancestors and its descendants without recursion.",
	Type: "Type", Result: "Result",
	QueryCache: "Query cache", CacheHit: "HIT: this page of posts was served from the cache, no SQL ran.",
	CacheMiss:  "MISS: the query ran against the database and its result was stored.",
	CacheFlush: "Flush the cache",
	Previous:   "Previous", Next: "Next",
	Draft: "draft", PublishedStatus: "published",
}

var turkish = Labels{
	Blog: "Blog", BlogLead: "Sıralanabilir sütunlar, sorgu dizesinden süzgeçler, önbellekli sorgular, çok modelli arama, iç içe kategoriler, revizyonlar ve hashid adresleri.",
	Home: "Ana sayfa", Categories: "Kategoriler",
	Search: "Ara", SearchHint: "Yazılarda ve kategorilerde ara",
	SearchLead: "Yazılar ve kategoriler üzerinde tek arama. Her sonuç modelinin türünü taşır.",
	NoResults:  "Sonuç bulunamadı.",
	NewPost:    "Yeni yazı", EditPost: "Yazıyı düzenle",
	Filter: "Süz", Reset: "Sıfırla",
	Title: "Başlık", Body: "İçerik", Slug: "Slug",
	Category: "Kategori", Status: "Durum",
	Locale: "Dil", Views: "Görüntüleme",
	Published: "Yayın", Updated: "Güncelleme",
	AnyStatus: "Her durum", AnyLocale: "Her dil",
	AnyCategory: "Her kategori", All: "Tümü",
	TitleContains: "Başlıkta geçen", NoPosts: "Bu süzgeçlerle eşleşen yazı yok.",
	Hashid: "Hashid", DecodedID: "çözülünce id",
	Revisions: "Revizyon geçmişi", NoRevisions: "Henüz revizyon yok. Bir revizyon için yazıyı düzenleyin.",
	Who: "Kim", What: "Ne", Old: "Eski değer", New: "Yeni değer",
	When: "Ne zaman", Guest: "ziyaretçi",
	Save: "Kaydet", Cancel: "Vazgeç",
	Language: "Dil",
	Depth:    "Derinlik", Ancestors: "Üst kategoriler",
	Descendants: "Alt kategoriler", PostCount: "Yazılar",
	Tree: "Kategori ağacı", TreeLead: "İç içe küme: her satır derinliğini, üstlerini ve altlarını özyineleme olmadan bilir.",
	Type: "Tür", Result: "Sonuç",
	QueryCache: "Sorgu önbelleği", CacheHit: "İSABET: bu yazı sayfası önbellekten geldi, SQL çalışmadı.",
	CacheMiss:  "ISKA: sorgu veritabanında çalıştı ve sonucu saklandı.",
	CacheFlush: "Önbelleği boşalt",
	Previous:   "Önceki", Next: "Sonraki",
	Draft: "taslak", PublishedStatus: "yayında",
}

// LabelsFor returns the labels of a locale, English for an unknown one.
func LabelsFor(locale string) Labels {
	if locale == "tr" {
		return turkish
	}

	return english
}
