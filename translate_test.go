package translate

import (
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		opts    []Option
		wantErr bool
	}{
		{
			name:    "default options",
			opts:    nil,
			wantErr: false,
		},
		{
			name: "with custom chinese to english",
			opts: []Option{
				WithCustomChinese2English(TranslateMap{
					"测试": "test",
				}),
			},
			wantErr: false,
		},
		{
			name: "with custom english to chinese",
			opts: []Option{
				WithCustomEnglish2Chinese(TranslateMap{
					"test": "测试",
				}),
			},
			wantErr: false,
		},
		{
			name: "with custom segmenter",
			opts: []Option{
				WithSegmenter(&DefaultSegmenter{}),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.opts...)
			if (err != nil) != tt.wantErr {
				t.Errorf("New() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestChinese2English(t *testing.T) {
	translator, err := New()
	if err != nil {
		t.Fatalf("Failed to create translator: %v", err)
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "原神",
			input:    "原神",
			expected: "Genshin Impact",
		},
		{
			name:     "王者荣耀",
			input:    " 王者 荣耀",
			expected: "Honor of Kings",
		},
		{
			name:     "英雄联盟",
			input:    "英雄 联盟",
			expected: "League of Legends",
		},
		{
			name:     "绝地求生",
			input:    "绝地求生",
			expected: "PUBG",
		},
		{
			name:     "和平精英",
			input:    "和平精英",
			expected: "Peacekeeper Elite",
		},
		{
			name:     "穿越火线",
			input:    "穿越火线",
			expected: "CrossFire",
		},
		{
			name:     "地下城与勇士",
			input:    "地下城与勇士",
			expected: "Dungeon & Fighter",
		},
		{
			name:     "QQ飞车",
			input:    "QQ飞车",
			expected: "QQ Speed",
		},
		{
			name:     "逆战",
			input:    "逆战",
			expected: "Crisis Action",
		},
		{
			name:     "使命召唤",
			input:    "使命召唤",
			expected: "Call of Duty",
		},
		{
			name:     "战地",
			input:    "战地",
			expected: "Battlefield",
		},
		{
			name:     "FIFA",
			input:    "FIFA",
			expected: "FIFA",
		},
		{
			name:     "NBA 2K",
			input:    "NBA 2K",
			expected: "NBA 2K",
		},
		{
			name:     "极品飞车",
			input:    "极品飞车",
			expected: "Need for Speed",
		},
		{
			name:     "模拟人生",
			input:    "模拟人生",
			expected: "The Sims",
		},
		{
			name:     "质量效应",
			input:    "质量效应",
			expected: "Mass Effect",
		},
		{
			name:     "龙腾世纪",
			input:    "龙腾世纪",
			expected: "Dragon Age",
		},
		{
			name:     "星球大战",
			input:    "星球大战",
			expected: "Star Wars",
		},
		{
			name:     "泰坦陨落",
			input:    "泰坦陨落",
			expected: "Titanfall",
		},
		{
			name:     "Apex英雄",
			input:    "Apex英雄",
			expected: "Apex Legends",
		},
		{
			name:     "暗黑破坏神",
			input:    "暗黑破坏神",
			expected: "Diablo",
		},
		{
			name:     "魔兽世界",
			input:    "魔兽世界",
			expected: "World of Warcraft",
		},
		{
			name:     "守望先锋",
			input:    "守望先锋",
			expected: "Overwatch",
		},
		{
			name:     "炉石传说",
			input:    "炉石传说",
			expected: "Hearthstone",
		},
		{
			name:     "风暴英雄",
			input:    "风暴英雄",
			expected: "Heroes of the Storm",
		},
		{
			name:     "星际争霸",
			input:    "星际争霸",
			expected: "StarCraft",
		},
		{
			name:     "帝国时代",
			input:    "帝国时代",
			expected: "Age of Empires",
		},
		{
			name:     "艾尔登法环",
			input:    "艾尔登法环",
			expected: "Elden Ring",
		},
		{
			name:     "只狼",
			input:    "只狼",
			expected: "Sekiro",
		},
		{
			name:     "黑暗之魂",
			input:    "黑暗之魂",
			expected: "Dark Souls",
		},
		{
			name:     "血源诅咒",
			input:    "血源诅咒",
			expected: "Bloodborne",
		},
		{
			name:     "怪物猎人",
			input:    "怪物猎人",
			expected: "Monster Hunter",
		},
		{
			name:     "生化危机",
			input:    "生化危机",
			expected: "Resident Evil",
		},
		{
			name:     "街头霸王",
			input:    "街头霸王",
			expected: "Street Fighter",
		},
		{
			name:     "铁拳",
			input:    "铁拳",
			expected: "Tekken",
		},
		{
			name:     "拳皇",
			input:    "拳皇",
			expected: "The King of Fighters",
		},
		{
			name:     "赛博朋克2077",
			input:    "赛博朋克2077",
			expected: "Cyberpunk 2077",
		},
		{
			name:     "巫师",
			input:    "巫师",
			expected: "The Witcher",
		},
		{
			name:     "最终幻想",
			input:    "最终幻想",
			expected: "Final Fantasy",
		},
		{
			name:     "尼尔",
			input:    "尼尔",
			expected: "NieR",
		},
		{
			name:     "战神",
			input:    "战神",
			expected: "God of War",
		},
		{
			name:     "地平线",
			input:    "地平线",
			expected: "Horizon",
		},
		{
			name:     "漫威蜘蛛侠",
			input:    "漫威蜘蛛侠",
			expected: "Marvel's Spider-Man",
		},
		{
			name:     "对马岛之魂",
			input:    "对马岛之魂",
			expected: "Ghost of Tsushima",
		},
		{
			name:     "最后生还者",
			input:    "最后生还者",
			expected: "The Last of Us",
		},
		{
			name:     "神秘海域",
			input:    "神秘海域",
			expected: "Uncharted",
		},
		{
			name:     "死亡搁浅",
			input:    "死亡搁浅",
			expected: "Death Stranding",
		},
		{
			name:     "我的世界",
			input:    "我的世界",
			expected: "Minecraft",
		},
		{
			name:     "泰拉瑞亚",
			input:    "泰拉瑞亚",
			expected: "Terraria",
		},
		{
			name:     "星露谷物语",
			input:    "星露谷物语",
			expected: "Stardew Valley",
		},
		{
			name:     "环世界",
			input:    "环世界",
			expected: "RimWorld",
		},
		{
			name:     "异星工厂",
			input:    "异星工厂",
			expected: "Factorio",
		},
		{
			name:     "文明",
			input:    "文明",
			expected: "Civilization",
		},
		{
			name:     "原神 with spaces",
			input:    " 原 神 ",
			expected: "Genshin Impact",
		},
		{
			name:     "王者荣耀 with spaces",
			input:    " 王者 荣耀 ",
			expected: "Honor of Kings",
		},
		{
			name:     "英雄联盟 with spaces",
			input:    " 英雄 联盟 ",
			expected: "League of Legends",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := translator.Chinese2English(tt.input)
			if err != nil {
				t.Errorf("Chinese2English() error = %v", err)
				return
			}
			if result != tt.expected {
				t.Errorf("Chinese2English() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestEnglish2Chinese(t *testing.T) {
	translator, err := New()
	if err != nil {
		t.Fatalf("Failed to create translator: %v", err)
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Genshin Impact",
			input:    "Genshin Impact",
			expected: "原神",
		},
		{
			name:     "Honor of Kings",
			input:    "Honor of Kings",
			expected: "王者荣耀",
		},
		{
			name:     "League of Legends",
			input:    "League of Legends",
			expected: "英雄联盟",
		},
		{
			name:     "PUBG",
			input:    "PUBG",
			expected: "绝地求生",
		},
		{
			name:     "Peacekeeper Elite",
			input:    "Peacekeeper Elite",
			expected: "和平精英",
		},
		{
			name:     "CrossFire",
			input:    "CrossFire",
			expected: "穿越火线",
		},
		{
			name:     "Dungeon & Fighter",
			input:    "Dungeon & Fighter",
			expected: "地下城与勇士",
		},
		{
			name:     "QQ Speed",
			input:    "QQ Speed",
			expected: "QQ飞车",
		},
		{
			name:     "Crisis Action",
			input:    "Crisis Action",
			expected: "逆战",
		},
		{
			name:     "Call of Duty",
			input:    "Call of Duty",
			expected: "使命召唤",
		},
		{
			name:     "Battlefield",
			input:    "Battlefield",
			expected: "战地",
		},
		{
			name:     "FIFA",
			input:    "FIFA",
			expected: "FIFA",
		},
		{
			name:     "NBA 2K",
			input:    "NBA 2K",
			expected: "NBA 2K",
		},
		{
			name:     "Need for Speed",
			input:    "Need for Speed",
			expected: "极品飞车",
		},
		{
			name:     "The Sims",
			input:    "The Sims",
			expected: "模拟人生",
		},
		{
			name:     "Mass Effect",
			input:    "Mass Effect",
			expected: "质量效应",
		},
		{
			name:     "Dragon Age",
			input:    "Dragon Age",
			expected: "龙腾世纪",
		},
		{
			name:     "Star Wars",
			input:    "Star Wars",
			expected: "星球大战",
		},
		{
			name:     "Titanfall",
			input:    "Titanfall",
			expected: "泰坦陨落",
		},
		{
			name:     "Apex Legends",
			input:    "Apex Legends",
			expected: "Apex英雄",
		},
		{
			name:     "Diablo",
			input:    "Diablo",
			expected: "暗黑破坏神",
		},
		{
			name:     "World of Warcraft",
			input:    "World of Warcraft",
			expected: "魔兽世界",
		},
		{
			name:     "Overwatch",
			input:    "Overwatch",
			expected: "守望先锋",
		},
		{
			name:     "Hearthstone",
			input:    "Hearthstone",
			expected: "炉石传说",
		},
		{
			name:     "Heroes of the Storm",
			input:    "Heroes of the Storm",
			expected: "风暴英雄",
		},
		{
			name:     "StarCraft",
			input:    "StarCraft",
			expected: "星际争霸",
		},
		{
			name:     "Age of Empires",
			input:    "Age of Empires",
			expected: "帝国时代",
		},
		{
			name:     "Elden Ring",
			input:    "Elden Ring",
			expected: "艾尔登法环",
		},
		{
			name:     "Sekiro",
			input:    "Sekiro",
			expected: "只狼",
		},
		{
			name:     "Dark Souls",
			input:    "Dark Souls",
			expected: "黑暗之魂",
		},
		{
			name:     "Bloodborne",
			input:    "Bloodborne",
			expected: "血源诅咒",
		},
		{
			name:     "Monster Hunter",
			input:    "Monster Hunter",
			expected: "怪物猎人",
		},
		{
			name:     "Resident Evil",
			input:    "Resident Evil",
			expected: "生化危机",
		},
		{
			name:     "Street Fighter",
			input:    "Street Fighter",
			expected: "街头霸王",
		},
		{
			name:     "Tekken",
			input:    "Tekken",
			expected: "铁拳",
		},
		{
			name:     "The King of Fighters",
			input:    "The King of Fighters",
			expected: "拳皇",
		},
		{
			name:     "Cyberpunk 2077",
			input:    "Cyberpunk 2077",
			expected: "赛博朋克2077",
		},
		{
			name:     "The Witcher",
			input:    "The Witcher",
			expected: "巫师",
		},
		{
			name:     "Final Fantasy",
			input:    "Final Fantasy",
			expected: "最终幻想",
		},
		{
			name:     "NieR",
			input:    "NieR",
			expected: "尼尔",
		},
		{
			name:     "God of War",
			input:    "God of War",
			expected: "战神",
		},
		{
			name:     "Horizon",
			input:    "Horizon",
			expected: "地平线",
		},
		{
			name:     "Marvel's Spider-Man",
			input:    "Marvel's Spider-Man",
			expected: "漫威蜘蛛侠",
		},
		{
			name:     "Ghost of Tsushima",
			input:    "Ghost of Tsushima",
			expected: "对马岛之魂",
		},
		{
			name:     "The Last of Us",
			input:    "The Last of Us",
			expected: "最后生还者",
		},
		{
			name:     "Uncharted",
			input:    "Uncharted",
			expected: "神秘海域",
		},
		{
			name:     "Death Stranding",
			input:    "Death Stranding",
			expected: "死亡搁浅",
		},
		{
			name:     "Minecraft",
			input:    "Minecraft",
			expected: "我的世界",
		},
		{
			name:     "Terraria",
			input:    "Terraria",
			expected: "泰拉瑞亚",
		},
		{
			name:     "Stardew Valley",
			input:    "Stardew Valley",
			expected: "星露谷物语",
		},
		{
			name:     "RimWorld",
			input:    "RimWorld",
			expected: "环世界",
		},
		{
			name:     "Factorio",
			input:    "Factorio",
			expected: "异星工厂",
		},
		{
			name:     "Civilization",
			input:    "Civilization",
			expected: "文明",
		},
		{
			name:     "Genshin Impact with spaces",
			input:    " Genshin Impact ",
			expected: "原神",
		},
		{
			name:     "Honor of Kings with spaces",
			input:    " Honor of Kings ",
			expected: "王者荣耀",
		},
		{
			name:     "League of Legends with spaces",
			input:    " League of Legends ",
			expected: "英雄联盟",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := translator.English2Chinese(tt.input)
			if err != nil {
				t.Errorf("English2Chinese() error = %v", err)
				return
			}
			if result != tt.expected {
				t.Errorf("English2Chinese() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestWithCustomMappings(t *testing.T) {
	customMap := TranslateMap{
		"我的游戏":    "My Game",
		"My Game": "我的游戏",
	}

	translator, err := New(
		WithCustomChinese2English(customMap),
		WithCustomEnglish2Chinese(customMap),
	)
	if err != nil {
		t.Fatalf("Failed to create translator: %v", err)
	}

	tests := []struct {
		name     string
		method   string
		input    string
		expected string
	}{
		{
			name:     "custom chinese to english",
			method:   "Chinese2English",
			input:    "我的游戏",
			expected: "My Game",
		},
		{
			name:     "custom english to chinese",
			method:   "English2Chinese",
			input:    "My Game",
			expected: "我的游戏",
		},
		{
			name:     "default mapping still works",
			method:   "Chinese2English",
			input:    "原神",
			expected: "Genshin Impact",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result string
			var err error

			if tt.method == "Chinese2English" {
				result, err = translator.Chinese2English(tt.input)
			} else {
				result, err = translator.English2Chinese(tt.input)
			}

			if err != nil {
				t.Errorf("%s() error = %v", tt.method, err)
				return
			}
			if result != tt.expected {
				t.Errorf("%s() = %v, want %v", tt.method, result, tt.expected)
			}
		})
	}
}

func TestConcurrency(t *testing.T) {
	translator, err := New()
	if err != nil {
		t.Fatalf("Failed to create translator: %v", err)
	}

	done := make(chan bool, 10)

	for i := 0; i < 5; i++ {
		go func() {
			_, _ = translator.Chinese2English("原神 王者荣耀 英雄联盟")
			done <- true
		}()
		go func() {
			_, _ = translator.English2Chinese("Genshin Impact Honor of Kings League of Legends")
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

func BenchmarkChinese2English(b *testing.B) {
	translator, err := New()
	if err != nil {
		b.Fatalf("Failed to create translator: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = translator.Chinese2English("原神 王者荣耀 英雄联盟")
	}
}

func BenchmarkEnglish2Chinese(b *testing.B) {
	translator, err := New()
	if err != nil {
		b.Fatalf("Failed to create translator: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = translator.English2Chinese("Genshin Impact Honor of Kings League of Legends")
	}
}
