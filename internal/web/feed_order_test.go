package web

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestFeedOrderPreferences(t *testing.T) {
	p := preferences{Theme: "auto", Lang: "en"}
	if !p.valid() {
		t.Fatal("older preferences without an order should remain valid")
	}
	p.FeedOrder = map[string][]int64{"gA": {42, 3, 5}, "gB": {5, 42}, "removed": {3}}
	if !p.valid() {
		t.Fatal("each folder may rank the same feed independently")
	}
	data, err := json.Marshal(p)
	var saved preferences
	if err != nil || json.Unmarshal(data, &saved) != nil || !reflect.DeepEqual(saved.FeedOrder, p.FeedOrder) {
		t.Fatal("custom feed order did not round-trip")
	}
	remapFeedOrder(saved.FeedOrder, map[int64]int64{42: 2, 5: 1})
	want := map[string][]int64{"gA": {2, 1}, "gB": {1, 2}}
	if !reflect.DeepEqual(saved.FeedOrder, want) {
		t.Fatalf("import should remap feed references and skip missing subscriptions, got %v", saved.FeedOrder)
	}
	for _, invalid := range []map[string][]int64{
		{"gA": {42, 42}}, {"gA": {0}}, {"gA": {-1}}, {"gA": nil},
		{"": {1}}, {strings.Repeat("x", 2049): {1}}, {"gA": make([]int64, 5001)},
	} {
		p.FeedOrder = invalid
		if p.valid() {
			t.Fatal("invalid feed order accepted")
		}
	}
}

func TestFolderOrderPreferences(t *testing.T) {
	p := preferences{Theme: "auto", Lang: "en", FolderOrder: []string{"gTech", "Ohne Ordner", "gArt%20%26%20Culture"}}
	if !p.valid() {
		t.Fatal("folder order including Unfiled must be accepted")
	}
	data, err := json.Marshal(p)
	var saved preferences
	if err != nil || json.Unmarshal(data, &saved) != nil || !reflect.DeepEqual(saved.FolderOrder, p.FolderOrder) {
		t.Fatal("folder order did not round-trip")
	}
	for _, invalid := range [][]string{{""}, {"gA", "gA"}, {strings.Repeat("x", 2049)}, make([]string, 5002)} {
		p.FolderOrder = invalid
		if p.valid() {
			t.Fatal("invalid folder order accepted")
		}
	}
}
