package publishing

import (
	"slices"

	"github.com/firefly-zero/api.fireflyzero.com/lib/db"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shared"
	"github.com/orsinium-labs/josh"
)

type Group struct {
	Slug       string     `json:"slug"`
	Categories []Category `json:"categories"`
}

type Category struct {
	Group    string `json:"group"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Icon     string `json:"icon,omitempty"`
	AppCount uint32 `json:"app_count"`
}

var categories = []Group{
	{Slug: "type", Categories: []Category{
		{Slug: "game", Name: "Game", Icon: "fa-solid fa-dice"},
		{Slug: "tool", Name: "Tool", Icon: "fa-solid fa-wrench"},
		{Slug: "tech", Name: "Tech demo"},
		{Slug: "music", Name: "Music", Icon: "fa-solid fa-music"},
		{Slug: "demo", Name: "Demo scene"},
	}},
	{Slug: "genre", Categories: []Category{
		{Slug: "action", Name: "Action", Icon: "fa-solid fa-person-running"},
		{Slug: "adventure", Name: "Adventure", Icon: "fa-solid fa-map"},
		{Slug: "educational", Name: "Educational", Icon: "fa-solid fa-user-graduate"},
		{Slug: "idle", Name: "Idle", Icon: "fa-solid fa-hourglass-half"},
		{Slug: "puzzle", Name: "Puzzle", Icon: "fa-solid fa-puzzle-piece"},
		{Slug: "racing", Name: "Racing", Icon: "fa-solid fa-flag-checkered"},
		{Slug: "rpg", Name: "Role-playing", Icon: "fa-solid fa-hat-wizard"},
		{Slug: "simulation", Name: "Simulation", Icon: "fa-solid fa-plane"},
		{Slug: "sports", Name: "Sports", Icon: "fa-solid fa-person-snowboarding"},
		{Slug: "strategy", Name: "Strategy", Icon: "fa-solid fa-chess"},
		{Slug: "other", Name: "Other", Icon: "fa-solid fa-calculator"},
	}},
	{Slug: "perspective", Categories: []Category{
		{Slug: "1st-person", Name: "1st-person"},
		{Slug: "3rd-person", Name: "3rd-person"},
		{Slug: "audio-game", Name: "Audio game"},
		{Slug: "behind-view", Name: "Behind view"},
		{Slug: "diagonal-down", Name: "Diagonal-down"},
		{Slug: "side-view", Name: "Side view"},
		{Slug: "text-based", Name: "Text-based"},
		{Slug: "top-down", Name: "Top-down"},
	}},
	{Slug: "pacing", Categories: []Category{
		{Slug: "meditative", Name: "Meditative"},
		{Slug: "persistent", Name: "Persistent"},
		{Slug: "real-time", Name: "Real-time"},
		{Slug: "turn-based", Name: "Turn-based"},
	}},
	{Slug: "gameplay", Categories: []Category{
		{Slug: "4x", Name: "4X"},
		{Slug: "action-rpg", Name: "Action RPG"},
		{Slug: "arcade", Name: "Arcade"},
		{Slug: "artillery", Name: "Artillery"},
		{Slug: "beat-em-up", Name: "Beat 'em up / brawler"},
		{Slug: "board-game", Name: "Board game"},
		{Slug: "cards", Name: "Cards / tiles"},
		{Slug: "chess", Name: "Chess"},
		{Slug: "city-building", Name: "City building"},
		{Slug: "dating-simulation", Name: "Dating simulation"},
		{Slug: "falling-block", Name: "Falling block puzzle"},
		{Slug: "fighting", Name: "Fighting"},
		{Slug: "gambling", Name: "Gambling elements"},
		{Slug: "trivia", Name: "Game show / trivia / quiz"},
		{Slug: "graphic-adventure", Name: "Graphic adventure"},
		{Slug: "hack-and-slash", Name: "Hack and slash"},
		{Slug: "hidden-object", Name: "Hidden object"},
		{Slug: "hunting", Name: "Hunting"},
		{Slug: "interactive-book", Name: "Interactive book"},
		{Slug: "interactive-fiction", Name: "Interactive fiction / text adventure"},
		{Slug: "japanese-rpg", Name: "Japanese-style RPG"},
		{Slug: "japanese-adventure", Name: "Japanese-style adventure"},
		{Slug: "life-simulation", Name: "Life / social simulation"},
		{Slug: "business-simulation", Name: "Managerial / business simulation"},
		{Slug: "mental-training", Name: "Mental training"},
		{Slug: "metroidvania", Name: "Metroidvania"},
		{Slug: "mini-games", Name: "Mini-games"},
		{Slug: "music", Name: "Music / rhythm"},
		{Slug: "open-world", Name: "Open world"},
		{Slug: "pong", Name: "Paddle / Pong"},
		{Slug: "party", Name: "Party game"},
		{Slug: "pinball", Name: "Pinball"},
		{Slug: "platform", Name: "Platform"},
		{Slug: "puzzle", Name: "Puzzle elements"},
		{Slug: "qte", Name: "Quick Time Events"},
		{Slug: "rpg", Name: "RPG elements"},
		{Slug: "rail-shooter", Name: "Rail shooter"},
		{Slug: "rts", Name: "Real-time strategy"},
		{Slug: "rtt", Name: "Real-time tactics"},
		{Slug: "roguelike", Name: "Roguelike"},
		{Slug: "sandbox", Name: "Sandbox"},
		{Slug: "shooter", Name: "Shooter"},
		{Slug: "stealth", Name: "Stealth"},
		{Slug: "survival-horror", Name: "Survival horror"},
		{Slug: "tactical-rpg", Name: "Tactical RPG"},
		{Slug: "tactical-shooter", Name: "Tactical shooter"},
		{Slug: "tile-matching", Name: "Tile matching puzzle"},
		{Slug: "time-management", Name: "Time management"},
		{Slug: "timed-input", Name: "Timed input"},
		{Slug: "tower-defense", Name: "Tower defense"},
		{Slug: "trading", Name: "Trading / collectible card"},
		{Slug: "tricks", Name: "Tricks / stunts"},
		{Slug: "turn-based-strategy", Name: "Turn-based strategy"},
		{Slug: "turn-based-tactics", Name: "Turn-based tactics"},
		{Slug: "visual-novel", Name: "Visual novel"},
		{Slug: "wargame", Name: "Wargame"},
		{Slug: "word-construction", Name: "Word construction"},
	}},
	{Slug: "accessibility", Categories: []Category{
		{Slug: "colors", Name: "Requires color recognition", Icon: "fa-solid fa-circles-overlap-3"},
		{Slug: "sound", Name: "Requires hearing audio", Icon: "fa-solid fa-ear-waveform"},
		{Slug: "difficulty", Name: "Difficulty/speed cannot be adjusted", Icon: "fa-solid fa-gauge"},
		{Slug: "reaction", Name: "Requires good reaction and timed inputs", Icon: "fa-solid fa-truck-fast"},
		{Slug: "two-handed", Name: "Requires using buttons and touchpad at the same time", Icon: "fa-solid fa-hands"},
		{Slug: "multi-button", Name: "Requires pressing several buttons at the same time", Icon: "fa-solid fa-hand-scissors"},
		{Slug: "reading", Name: "Requires reading and understanding text to progress", Icon: "fa-solid fa-file-lines"},
		{Slug: "flashing", Name: "Contains flashing lights", Icon: "fa-solid fa-bolt"},
		{Slug: "dizziness", Name: "Contains rapid movement that can cause dizziness", Icon: "fa-solid fa-face-dizzy"},
		{Slug: "spiders", Name: "Contains spiders or spider-like creatures", Icon: "fa-solid fa-bug"},
	}},
	{Slug: "programming-language", Categories: []Category{
		{Slug: "as", Name: "AssemblyScript"},
		{Slug: "bitsy", Name: "Bitsy"},
		{Slug: "blockly", Name: "Blockly"},
		{Slug: "bulb", Name: "Bulb Script"},
		{Slug: "c", Name: "C"},
		{Slug: "chip8", Name: "CHIP-8"},
		{Slug: "csharp", Name: "C#"},
		{Slug: "cpp", Name: "C++"},
		{Slug: "elixir", Name: "Elixir"},
		{Slug: "go", Name: "Go", Icon: "fa-brands fa-golang"},
		{Slug: "haskell", Name: "Haskell"},
		{Slug: "java", Name: "Java"},
		{Slug: "js", Name: "JavaScript", Icon: "fa-brands fa-js"},
		{Slug: "julia", Name: "Julia"},
		{Slug: "lua", Name: "Lua"},
		{Slug: "moonbit", Name: "MoonBit"},
		{Slug: "nelua", Name: "Nelua"},
		{Slug: "odin", Name: "Odin"},
		{Slug: "python", Name: "Python", Icon: "fa-brands fa-python"},
		{Slug: "ruby", Name: "Ruby"},
		{Slug: "rust", Name: "Rust", Icon: "fa-brands fa-rust"},
		{Slug: "swift", Name: "Swift"},
		{Slug: "zig", Name: "Zig"},
	}},
	{Slug: "events", Categories: []Category{
		{Slug: "jam1", Name: "Gamejam #1: Fireflies"},
		{Slug: "jam2", Name: "Gamejam #2: Surprise"},
		{Slug: "jam3", Name: "Gamejam #3: Ghosts"},
	}},
}

func categoryExists(fullSlug string) bool {
	for _, group := range categories {
		for _, cat := range group.Categories {
			if fullSlug == group.Slug+"/"+cat.Slug {
				return true
			}
		}
	}
	return false
}

// GET /categories
//
// List all app categories.
func ListCategories(r josh.Req) josh.Resp {
	queries := josh.Must(josh.GetSingleton[*db.Queries](r))

	apps, err := queries.ListApps(r.Context())
	if err != nil {
		return shared.ServerErrorR(r, "failed to fetch categories", err)
	}
	counts := make(map[string]uint32)
	for _, app := range apps {
		for _, slug := range app.Categories {
			counts[slug]++
		}
	}

	resps := make([]Group, len(categories))
	for i, group := range categories {
		group.Categories = slices.Clone(group.Categories)
		for i, cat := range group.Categories {
			group.Categories[i].AppCount = counts[group.Slug+"/"+cat.Slug]
		}
		resps[i] = group
	}
	return josh.Ok(resps)
}
