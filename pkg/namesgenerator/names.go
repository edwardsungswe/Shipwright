package namesgenerator

import (
	"math/rand"
)

var adjectives = []string{
	"bold", "brave", "calm", "clever", "eager",
	"fair", "gentle", "happy", "keen", "kind",
	"lively", "noble", "proud", "quick", "sharp",
	"steady", "swift", "warm", "wise", "witty",
	"agile", "bright", "daring", "epic", "fierce",
	"golden", "hardy", "iron", "jolly", "loyal",
}

var nouns = []string{
	"anchor", "beacon", "compass", "dock", "engine",
	"fleet", "galley", "harbor", "inlet", "jetty",
	"keel", "lighthouse", "mast", "navigator", "oar",
	"port", "quay", "rudder", "sail", "tide",
	"vessel", "wharf", "yacht", "bow", "hull",
	"stern", "plank", "rigging", "captain", "voyage",
}

// Random generates a random container name in adjective_noun format.
func Random() string {
	adj := adjectives[rand.Intn(len(adjectives))]
	noun := nouns[rand.Intn(len(nouns))]
	return adj + "_" + noun
}
