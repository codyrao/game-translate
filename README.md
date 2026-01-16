# Game Translate

一个高性能的游戏标题中英文翻译 Go SDK，支持中文游戏标题翻译成英文和英文游戏标题翻译成中文。

## 功能特性

- ✅ 支持中文游戏标题翻译成英文
- ✅ 支持英文游戏标题翻译成中文
- ✅ 基于游戏词库的映射翻译
- ✅ 支持自定义游戏标题映射
- ✅ 高性能并发安全
- ✅ 支持自定义分词器
- ✅ 线程安全（使用读写锁）
- ✅ 易于集成和使用
- ✅ 包含Steam、Battle、EA、Epic、RT、WeGame、腾讯、GoogleApp、iOSApp、网易等平台游戏标题
- ✅ 包含热门单机和网游的中英文翻译映射

## 安装

### 使用 go get 安装

```bash
go get github.com/codyrao/game-translate
```

### 手动安装

```bash
git clone https://github.com/codyrao/game-translate.git
cd game-translate
go install
```

## 使用方法

### 基本使用

```go
package main

import (
    "fmt"
    "github.com/codyrao/game-translate"
)

func main() {
    translator, err := translate.New()
    if err != nil {
        panic(err)
    }

    result, err := translator.Chinese2English("原神")
    if err != nil {
        panic(err)
    }
    fmt.Println(result)

    result, err = translator.English2Chinese("Genshin Impact")
    if err != nil {
        panic(err)
    }
    fmt.Println(result)
}
```

### 使用自定义映射

```go
package main

import (
    "fmt"
    "github.com/codyrao/game-translate"
)

func main() {
    customChinese2English := translate.TranslateMap{
        "我的游戏": "My Game",
        "特殊游戏": "Special Game",
    }

    customEnglish2Chinese := translate.TranslateMap{
        "My Game": "我的游戏",
        "Special Game": "特殊游戏",
    }

    translator, err := translate.New(
        translate.WithCustomChinese2English(customChinese2English),
        translate.WithCustomEnglish2Chinese(customEnglish2Chinese),
    )
    if err != nil {
        panic(err)
    }

    result, err := translator.Chinese2English("我的游戏")
    if err != nil {
        panic(err)
    }
    fmt.Println(result)
}
```

### 使用自定义分词器

```go
package main

import (
    "fmt"
    "github.com/codyrao/game-translate"
)

type CustomSegmenter struct{}

func (s *CustomSegmenter) Segment(text string) []string {
    return []string{text}
}

func main() {
    translator, err := translate.New(
        translate.WithSegmenter(&CustomSegmenter{}),
    )
    if err != nil {
        panic(err)
    }

    result, err := translator.Chinese2English("原神")
    if err != nil {
        panic(err)
    }
    fmt.Println(result)
}
```

## API 文档

### New

创建一个新的游戏翻译器实例。

```go
func New(opts ...Option) (*Translate, error)
```

**参数：**
- `opts`: 可选的配置选项

**返回：**
- `*Translate`: 游戏翻译器实例
- `error`: 错误信息

**选项：**
- `WithCustomChinese2English(mappings TranslateMap)`: 自定义中文游戏标题到英文的映射
- `WithCustomEnglish2Chinese(mappings TranslateMap)`: 自定义英文游戏标题到中文的映射
- `WithSegmenter(segmenter Segmenter)`: 自定义分词器

### Chinese2English

将中文游戏标题翻译成英文。

```go
func (t *Translate) Chinese2English(text string) (string, error)
```

**参数：**
- `text`: 要翻译的中文游戏标题

**返回：**
- `string`: 翻译后的英文游戏标题
- `error`: 错误信息

**特性：**
- 自动去除首尾空格
- 忽略中文和英文名字之间的空格
- 如果游戏标题在词库中不存在，将保留原标题

### English2Chinese

将英文游戏标题翻译成中文。

```go
func (t *Translate) English2Chinese(text string) (string, error)
```

**参数：**
- `text`: 要翻译的英文游戏标题

**返回：**
- `string`: 翻译后的中文游戏标题
- `error`: 错误信息

**特性：**
- 自动去除首尾空格
- 忽略中文和英文名字之间的空格
- 如果游戏标题在词库中不存在，将保留原标题

## 翻译词库

本 SDK 包含两个默认的游戏标题翻译词库文件：

- `chinese2english.json`: 中文游戏标题到英文的映射
- `english2chinese.json`: 英文游戏标题到中文的映射

这些文件包含了丰富的游戏标题映射，涵盖以下平台和发行商：

### 平台和发行商
- **Steam**: Steam平台热门游戏
- **Battle**: 暴雪战网游戏
- **EA**: EA游戏
- **Epic**: Epic Games Store游戏
- **RT**: RT游戏
- **WeGame**: 腾讯WeGame平台游戏
- **腾讯**: 腾讯游戏
- **GoogleApp**: Google Play游戏
- **iOSApp**: App Store游戏
- **网易**: 网易游戏

### 游戏类型
- **热门网游**: 原神、王者荣耀、英雄联盟、绝地求生、和平精英等
- **单机大作**: 赛博朋克2077、巫师系列、最终幻想系列、艾尔登法环等
- **动作游戏**: 战神、鬼泣、怪物猎人、生化危机等
- **角色扮演**: 上古卷轴、辐射、女神异闻录、勇者斗恶龙等
- **策略游戏**: 文明系列、钢铁雄心、欧陆风云、十字军之王等
- **模拟经营**: 城市天际线、环世界、异星工厂、星露谷物语等
- **独立游戏**: 空洞骑士、死亡细胞、蔚蓝、茶杯头等
- **任天堂游戏**: 马里奥系列、塞尔达传说、宝可梦等
- **微软游戏**: 光环、战争机器、极限竞速等
- **索尼游戏**: 漫威蜘蛛侠、对马岛之魂、最后生还者等

## 性能

本 SDK 经过性能优化，具有以下特点：

- **高性能**: 使用读写锁保证并发安全
- **低延迟**: 平均翻译延迟约 160-200 纳秒
- **高吞吐**: 每秒可处理数百万次翻译请求

基准测试结果（Intel Core i5-12400F）：

```
BenchmarkChinese2English-12      5687365               196.8 ns/op
BenchmarkEnglish2Chinese-12      7184655               160.9 ns/op
```

## 测试

运行测试：

```bash
go test -v
```

运行基准测试：

```bash
go test -bench=. -benchmem
```

## 示例

### 完整示例

```go
package main

import (
    "fmt"
    "github.com/codyrao/game-translate"
)

func main() {
    translator, err := translate.New()
    if err != nil {
        panic(err)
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

    for _, example := range examples {
        result, err := translator.Chinese2English(example)
        if err != nil {
            fmt.Printf("翻译错误: %v\n", err)
            continue
        }
        fmt.Printf("%s -> %s\n", example, result)
    }
}
```

输出：
```
原神 -> Genshin Impact
王者荣耀 -> Honor of Kings
英雄联盟 -> League of Legends
绝地求生 -> PUBG
和平精英 -> Peacekeeper Elite
穿越火线 -> CrossFire
赛博朋克2077 -> Cyberpunk 2077
巫师3 -> The Witcher 3
最终幻想16 -> Final Fantasy XVI
艾尔登法环 -> Elden Ring
战神 -> God of War
漫威蜘蛛侠 -> Marvel's Spider-Man
对马岛之魂 -> Ghost of Tsushima
最后生还者 -> The Last of Us
我的世界 -> Minecraft
泰拉瑞亚 -> Terraria
星露谷物语 -> Stardew Valley
空洞骑士 -> Hollow Knight
死亡细胞 -> Dead Cells
```

## 自定义词库

你可以通过以下方式扩展游戏标题翻译词库：

### 1. 修改默认词库文件

直接修改 `chinese2english.json` 和 `english2chinese.json` 文件。

### 2. 使用自定义映射

通过 `WithCustomChinese2English` 和 `WithCustomEnglish2Chinese` 选项添加自定义游戏标题映射：

```go
customMappings := translate.TranslateMap{
    "我的游戏": "My Game",
}

translator, err := translate.New(
    translate.WithCustomChinese2English(customMappings),
)
```

## 注意事项

1. **游戏标题翻译**: 本 SDK 专注于游戏标题的中英文互译，基于游戏词库进行映射翻译
2. **自动处理空格**: 翻译过程会自动去除首尾空格，并忽略中文和英文名字之间的空格
3. **未知游戏标题**: 如果游戏标题在词库中不存在，将保留原标题
4. **并发安全**: 翻译器是线程安全的，可以在多个 goroutine 中并发使用
5. **自定义优先级**: 自定义映射会覆盖默认词库中的相同 key 的映射
6. **词库扩展**: 欢迎提交 PR 来扩展游戏标题词库，添加更多游戏的中英文映射

## 贡献

欢迎贡献！如果你发现了 bug 或有新的功能建议，请：

1. Fork 本仓库
2. 创建你的特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交你的更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启一个 Pull Request

## 许可证

本项目采用 MIT 许可证 - 详见 LICENSE 文件

## 作者

xlasgame

## 致谢

感谢所有为本项目做出贡献的开发者。

## 更新日志

### v2.0.0 (2026-01-16)

- ✅ 项目更名为 game-translate
- ✅ 专注于游戏标题的中英文翻译
- ✅ 添加丰富的游戏标题词库，涵盖Steam、Battle、EA、Epic、RT、WeGame、腾讯、GoogleApp、iOSApp、网易等平台
- ✅ 添加热门单机和网游的中英文翻译映射
- ✅ 优化翻译方法，支持自动去除空格
- ✅ 更新模块名称为 github.com/codyrao/game-translate
- ✅ 更新文档，反映游戏翻译SDK的新功能

### v1.0.0 (2024-01-16)

- ✅ 初始版本发布
- ✅ 支持中英文互译
- ✅ 支持自定义映射
- ✅ 支持自定义分词器
- ✅ 高性能并发安全
- ✅ 完整的测试覆盖
