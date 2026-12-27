package schemas

import (
	. "github.com/orsinium-labs/valdo/valdo" //nolint:revive,staticcheck
)

func init() {
	country := S(MinLen(2), MaxLen(2), Pattern(`^[A-Z][A-Z]$`))
	item := O(
		P("id", S(MinLen(7))),
		P("qty", Int(Min(1))),
		P("variants", Nullable(A(S(MinLen(2), MaxLen(30)), MaxItems(1)))),
	)
	add("checkout", "_add", O(
		P("country", country),
		P("success_url", S(MinLen(11), MaxLen(200))),
		P("cancel_url", S(MinLen(11), MaxLen(200))),
		P("promotion", Nullable(S(MinLen(1), MaxLen(64)))),
		P("items", Array(item)),
	))
	add("checkout", "_resp", O(
		P("redirect_url", S(MinLen(11), MaxLen(200))),
	))
	add("shipping", "_add", O(
		P("country", country),
		P("items", Array(item)),
	))

	link := S(MinLen(11), MaxLen(240), Pattern(`^https://.+$`))
	name := S(MinLen(2), MaxLen(40))
	short := S(MinLen(4), MaxLen(140))
	details := S(MinLen(10), MaxLen(10_000))
	add("author", "_put", O(
		P("name", name),
		P("links", Map(link, MinProperties(1), MaxProperties(16))),
		P("short", short),

		P("details", Nullable(details)),
		P("pronouns", Nullable(S(MinLen(3), MaxLen(17), Pattern(`^[a-z]{1,8}/[a-z]{1,8}$`)))),
	))

	category := S(MinLen(9), MaxLen(65), Pattern(`^[a-z-]{4,}/[a-z0-9-]+$`))
	add("app", "_put", O(
		P("name", name),
		P("short", short),
		P("details", details),
		P("players", I(Min(1), Max(255))),
		P("visibility", Enum("hidden", "unlisted", "public")),
		P("categories", A(category, MinItems(1), MaxItems(30))),

		P("download", Nullable(link)),
		P("icon", Nullable(S(MinLen(12), MaxLen(64)))),
		P("links", Map(link, MaxProperties(16))),
	))

	errSchema := O(
		P("detail", S(MinLen(1))),
		P("code", S(MinLen(8), MaxLen(8))).Optional(),
		P("source", O(
			P("pointer", S(MinLen(2), MaxLen(64), Pattern(`\/[a-z_\/]+`))),
		)).Optional(),
	)
	registry["error"] = errSchema
	registry["failure"] = O(
		P("errors", A(errSchema, MinItems(1))),
	)
}
