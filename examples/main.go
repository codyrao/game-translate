package main

import (
	"fmt"
	"log"

	"github.com/codyrao/game-translate"
)

func main() {
	translator, err := translate.New()
	if err != nil {
		log.Fatalf("Failed to create translator: %v", err)
	}

	examples := []string{
		"原神",
		"王者荣耀",
		"英雄联盟",
		"绝地求生",
		"和平精英",
		"穿越火线",
		"赛博朋克2077",
		"巫师3",
		"最终幻想16",
		"艾尔登法环",
		"战神",
		"漫威蜘蛛侠",
		"对马岛之魂",
		"最后生还者",
		"我的世界",
		"泰拉瑞亚",
		"星露谷物语",
		"空洞骑士",
		"死亡细胞",
	}

	fmt.Println("Chinese to English Translation:")
	fmt.Println("================================")
	for _, example := range examples {
		result, err := translator.Chinese2English(example)
		if err != nil {
			log.Printf("Translation error: %v\n", err)
			continue
		}
		fmt.Printf("%s -> %s\n", example, result)
	}

	englishExamples := []string{
		"Genshin Impact",
		"Honor of Kings",
		"League of Legends",
		"PUBG",
		"Peacekeeper Elite",
		"CrossFire",
		"Cyberpunk 2077",
		"The Witcher 3",
		"Final Fantasy XVI",
		"Elden Ring",
		"God of War",
		"Marvel's Spider-Man",
		"Ghost of Tsushima",
		"The Last of Us",
		"Minecraft",
		"Terraria",
		"Stardew Valley",
		"Hollow Knight",
		"Dead Cells",
	}

	fmt.Println("\nEnglish to Chinese Translation:")
	fmt.Println("================================")
	for _, example := range englishExamples {
		result, err := translator.English2Chinese(example)
		if err != nil {
			log.Printf("Translation error: %v\n", err)
			continue
		}
		fmt.Printf("%s -> %s\n", example, result)
	}
}
