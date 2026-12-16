package aesthetic

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math/rand"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/tangjun1990/flygo/core/kcfg"
)

type colorbarItem struct {
	Num int    `json:"num"`
	URL string `json:"url"`
}

var globalColorbar = []colorbarItem{
	{
		1,
		"/colorbar/1.jpg",
	},
	{
		2,
		"/colorbar/2.jpg",
	},
	{
		3,
		"/colorbar/3.jpg",
	},
	{
		4,
		"/colorbar/4.jpg",

	},
	{
		5,
		"/colorbar/5.jpg",
	},
	{
		6,
		"/colorbar/6.jpg",
	},
	{
		7,
		"/colorbar/7.jpg",
	},
	{
		8,
		"/colorbar/8.jpg",
	},
	{
		9,
		"/colorbar/9.jpg",
	},
	{
		10,
		"/colorbar/10.jpg",
	},
	{
		11,
		"/colorbar/11.jpg",
	},
	{
		12,
		"/colorbar/12.jpg",
	},
	{
		13,
		"/colorbar/13.jpg",
	},
	{
		14,
		"/colorbar/14.jpg",
	},
	{
		15,
		"/colorbar/15.jpg",
	},
	{
		16,
		"/colorbar/16.jpg",
	},
	{
		17,
		"/colorbar/17.jpg",
	},
	{
		18,
		"/colorbar/18.jpg",
	},
	{
		19,
		"/colorbar/19.jpg",
	},	
	{
		20,
		"/colorbar/20.jpg",
	},	
	{
		21,
		"/colorbar/21.jpg",
	},	
	{
		22,
		"/colorbar/22.jpg",
	},	
	{
		23,
		"/colorbar/23.jpg",
	},	
	{
		24,
		"/colorbar/24.jpg",
	},	
	{
		25,
		"/colorbar/25.jpg",
	},	
	{
		26,
		"/colorbar/26.jpg",
	},	
	{
		27,
		"/colorbar/27.jpg",
	},	
	{
		28,
		"/colorbar/28.jpg",
	},	
	{
		29,
		"/colorbar/29.jpg",
	},	
	{
		30,
		"/colorbar/30.jpg",
	},	
	{
		31,
		"/colorbar/31.jpg",
	},	
	{
		32,
		"/colorbar/32.jpg",
	},	
	{
		33,
		"/colorbar/33.jpg",
	},	
	{
		34,
		"/colorbar/34.jpg",
	},	
	{
		35,
		"/colorbar/35.jpg",
	},	
	{
		36,
		"/colorbar/36.jpg",
	},	
	{
		37,
		"/colorbar/37.jpg",
	},	
	{
		38,
		"/colorbar/38.jpg",
	},	
	{
		39,
		"/colorbar/39.jpg",
	},	
	{
		40,
		"/colorbar/40.jpg",
	},	
}

type boxItemV3 struct {
	Num          int
	name         string
	StartX       int
	StartY       int
	Words        []string
	Colors       []int
	ColorBars    []int
	ColorComment string
	Tag          []string
	Comment      string
	Attitude     string
}

// 将globalImageV3定义的全部图片改为webp格式
var globalImageV3 = []string{
	"1-1-1.webp",
	"1-1-2.webp",
	"1-1-3.webp",
	"1-1-4.webp",
	"1-1-5.webp",
	"1-1-6.webp",
	"1-1-7.webp",
	"1-1-8.webp",
	"1-1-9.webp",
	"1-1-10.webp",
	"1-1-11.webp",
	"1-1-12.webp",
	"1-1-13.webp",
	"1-1-14.webp",
	"1-1-15.webp",
	"1-1-16.webp",
	"1-1-17.webp",
	"1-1-18.webp",
	"1-1-19.webp",
	"1-1-20.webp",
	"1-1-21.webp",
	"1-1-22.webp",
	"1-1-23.webp",
	"1-1-24.webp",
	"1-1-25.webp",
	"1-1-26.webp",
	"1-1-27.webp",
	"1-1-28.webp",
	"1-1-29.webp",

	"1-2-2.webp",
	"1-2-3.webp",
	"1-2-4.webp",
	"1-2-5.webp",
	"1-2-6.webp",
	"1-2-7.webp",
	"1-2-8.webp",
	"1-2-9.webp",
	"1-2-10.webp",
	"1-2-11.webp",
	"1-2-12.webp",
	"1-2-13.webp",
	"1-2-14.webp",
	"1-2-15.webp",
	"1-2-16.webp",
	"1-2-17.webp",
	"1-2-18.webp",
	"1-2-19.webp",
	"1-2-20.webp",
	"1-2-21.webp",
	"1-2-22.webp",
	"1-2-23.webp",
	"1-2-24.webp",
	"1-2-25.webp",
	"1-2-26.webp",
	"1-2-27.webp",
	"1-2-28.webp",
	"1-2-29.webp",

	"2-1-2.webp",
	"2-1-3.webp",
	"2-1-4.webp",
	"2-1-5.webp",
	"2-1-6.webp",
	"2-1-7.webp",
	"2-1-8.webp",
	"2-1-9.webp",
	"2-1-10.webp",
	"2-1-11.webp",
	"2-1-12.webp",
	"2-1-13.webp",
	"2-1-14.webp",
	"2-1-15.webp",
	"2-1-16.webp",
	"2-1-17.webp",
	"2-1-18.webp",
	"2-1-19.webp",
	"2-1-20.webp",
	"2-1-21.webp",
	"2-1-22.webp",
	"2-1-23.webp",
	"2-1-24.webp",
	"2-1-25.webp",
	"2-1-26.webp",
	"2-1-27.webp",
	"2-1-28.webp",
	"2-1-29.webp",

	"3-1-1.webp",
	"3-1-2.webp",
	"3-1-3.webp",
	"3-1-4.webp",
	"3-1-5.webp",
	"3-1-6.webp",
	"3-1-7.webp",
	"3-1-8.webp",
	"3-1-9.webp",
	"3-1-10.webp",
	"3-1-11.webp",
	"3-1-12.webp",
	"3-1-13.webp",
	"3-1-14.webp",
	"3-1-15.webp",
	"3-1-16.webp",
	"3-1-17.webp",
	"3-1-18.webp",
	"3-1-19.webp",
	"3-1-20.webp",
	"3-1-21.webp",
	"3-1-22.webp",
	"3-1-23.webp",
	"3-1-24.webp",
	"3-1-25.webp",
	"3-1-26.webp",
	"3-1-27.webp",
	"3-1-28.webp",
	"3-1-29.webp",

	"5-1-1.webp",
	"5-1-2.webp",
	"5-1-3.webp",
	"5-1-4.webp",
	"5-1-5.webp",
	"5-1-6.webp",
	"5-1-7.webp",
	"5-1-8.webp",
	"5-1-9.webp",
	"5-1-10.webp",
	"5-1-11.webp",
	"5-1-12.webp",
	"5-1-13.webp",
	"5-1-14.webp",
	"5-1-15.webp",
	"5-1-16.webp",
	"5-1-17.webp",
	"5-1-18.webp",
	"5-1-19.webp",
	"5-1-20.webp",
	"5-1-21.webp",
	"5-1-22.webp",
	"5-1-23.webp",
	"5-1-24.webp",
	"5-1-25.webp",
	"5-1-26.webp",
	"5-1-27.webp",
	"5-1-28.webp",
	"5-1-29.webp",

	"6-1-1.webp",
	"6-1-2.webp",
	"6-1-3.webp",
	"6-1-4.webp",
	"6-1-5.webp",
	"6-1-6.webp",
	"6-1-7.webp",
	"6-1-8.webp",
	"6-1-9.webp",
	"6-1-10.webp",
	"6-1-11.webp",
	"6-1-12.webp",
	"6-1-13.webp",
	"6-1-14.webp",
	"6-1-15.webp",
	"6-1-16.webp",
	"6-1-17.webp",
	"6-1-18.webp",
	"6-1-19.webp",
	"6-1-20.webp",
	"6-1-21.webp",
	"6-1-22.webp",
	"6-1-23.webp",
	"6-1-24.webp",
	"6-1-25.webp",
	"6-1-26.webp",
	"6-1-27.webp",
	"6-1-28.webp",
	"6-1-29.webp",

	"8-1-1.webp",
	"8-1-2.webp",
	"8-1-3.webp",
	"8-1-4.webp",
	"8-1-5.webp",
	"8-1-6.webp",
	"8-1-7.webp",
	"8-1-8.webp",
	"8-1-9.webp",
	"8-1-10.webp",
	"8-1-11.webp",
	"8-1-12.webp",
	"8-1-13.webp",
	"8-1-14.webp",
	"8-1-15.webp",
	"8-1-16.webp",
	"8-1-17.webp",
	"8-1-18.webp",
	"8-1-19.webp",
	"8-1-20.webp",
	"8-1-21.webp",
	"8-1-22.webp",
	"8-1-23.webp",
	"8-1-24.webp",
	"8-1-25.webp",
	"8-1-26.webp",
	"8-1-27.webp",
	"8-1-28.webp",
	"8-1-29.webp",

	"9-1-1.webp",
	"9-1-2.webp",
	"9-1-3.webp",
	"9-1-4.webp",
	"9-1-5.webp",
	"9-1-6.webp",
	"9-1-7.webp",
	"9-1-8.webp",
	"9-1-9.webp",
	"9-1-10.webp",
	"9-1-11.webp",
	"9-1-12.webp",
	"9-1-13.webp",
	"9-1-14.webp",
	"9-1-15.webp",
	"9-1-16.webp",
	"9-1-17.webp",
	"9-1-18.webp",
	"9-1-19.webp",
	"9-1-20.webp",
	"9-1-21.webp",
	"9-1-22.webp",
	"9-1-23.webp",
	"9-1-24.webp",
	"9-1-25.webp",
	"9-1-26.webp",
	"9-1-27.webp",
	"9-1-28.webp",
	"9-1-29.webp",
	"9-1-30.webp",
	"9-1-31.webp",
	"9-1-32.webp",
	"9-1-33.webp",
	"9-1-34.webp",
	"9-1-35.webp",
	"9-1-36.webp",
	"9-1-37.webp",
	"9-1-38.webp",
	"9-1-39.webp",
	"9-1-40.webp",
	"9-1-41.webp",
	"9-1-42.webp",
	"9-1-43.webp",
	"9-1-44.webp",
	"9-1-45.webp",
	"9-1-46.webp",
	"9-1-47.webp",
	"9-1-48.webp",
	"9-1-49.webp",
	"9-1-50.webp",
	"9-1-51.webp",
	"9-1-52.webp",
	"9-1-53.webp",
	"9-1-54.webp",
	"9-1-55.webp",
	"9-1-56.webp",
	"9-1-57.webp",
}

type subBoxItemV3 struct {
	Num     int
	name    string
	StartX  int
	StartY  int
	Words   []string
	Colors  []int
	Comment string
	RootBox int

	ColorComment string
	Tag          []string
	Attitude     string
}

// 图片采用29个分区，但可以映射到40个区
type ImageBoxItemV3 struct {
	Num int
	Name string
	SubBoxSet []int
}

func ImageBoxToSubBox(imageBoxNum int) []int {
	for _, item := range imageBoxV3 {
		if item.Num == imageBoxNum {
			return item.SubBoxSet
		}
	}
	return nil
}

var imageBoxV3 = []ImageBoxItemV3{
	{
		1,
		"可爱的",
		[]int{1},
	},
	{
		2,
		"亲和力",
		[]int{3},
	},
	{
		3,
		"阳光的",
		[]int{2,4,5},
	},
	{
		4,
		"动感的",
		[]int{6,7,8},
	},
	{
		5,
		"华丽的",
		[]int{9,10},
	},
	{
		6,
		"华丽的",
		[]int{11},
	},
	{
		7,
		"充实的",
		[]int{12},
	},
	{
		8,
		"粗犷的",
		[]int{13},
	},
	{
		9,
		"楚楚动人的",
		[]int{14},
	},
	{
		10,
		"浪漫的",
		[]int{15},
	},
	{
		11,
		"娇美的",
		[]int{16},
	},
	{
		12,
		"细致的",
		[]int{17},
	},
	{
		13,
		"优雅的",
		[]int{18,19},
	},
	{
		14,
		"自然的",
		[]int{20},
	},
	{
		15,
		"休闲的",
		[]int{21},
	},
	{
		16,
		"温和的",
		[]int{22},
	},
	{
		17,
		"惬意的",
		[]int{23,24},
	},
	{
		18,
		"静妙的",
		[]int{25},
	},
	{
		19,
		"洗练的",
		[]int{26},
	},
	{
		20,
		"知性的",
		[]int{27},
	},
	{
		21,
		"风度翩翩的",
		[]int{28},
	},
	{
		22,
		"传统的",
		[]int{29},
	},
	{
		23,
		"考究的",
		[]int{30,31},
	},
	{
		24,
		"厚重的",
		[]int{32},
	},
	{
		25,
		"格调的",
		[]int{33},
	},
	{
		26,
		"正式的",
		[]int{34},
	},
	{
		27,
		"简洁的",
		[]int{35,36},
	},
	{
		28,
		"青春的",
		[]int{37,38},
	},
	{
		29,
		"先进的",
		[]int{39,40},
	},
}

var subBoxV3 = []subBoxItemV3{
	{
		1,
		"可爱",
		360,
		465,
		[]string{"可爱的", "孩子气的", "伶俐的"},
		[]int{31, 33, 35},
		"你的内心世界充满治愈力，偏爱甜美、软糯、毫无攻击性的美感。你在审美上拒绝任何尖锐的棱角，容易被圆润的线条、马卡龙色系和充满童趣的事物打动。无论是穿搭还是日常小物件，你都喜欢那种能让人瞬间卸下防备、找回天真烂漫的质感。",
		2,
		"明度高的橘粉、浅黄、薄荷绿，像糖果一样甜美。色彩带有高明度与柔和感，不刺眼，给人带来快乐的视觉刺激。",
		[]string{"甜美软糯","治愈亲和","梦幻童趣","拒绝尖锐"},
		"拒绝尖锐，用圆润与甜美拥抱生活。",
	},

	{
		2,
		"阳光",
		150,
		745,
		[]string{"阳光的", "愉快的"},
		[]int{23, 30, 25},
		"你的审美自带一种明媚的正能量。你偏爱高明度、温暖且通透的视觉语言，喜欢阳光洒在身上的感觉。你容易被轻松、欢快的氛围打动，不压抑也不沉重。只要看到那些鲜亮温暖的色彩和材质，你就能感受到一种被暖意包围的活力，瞬间驱散内心的阴霾。",
		1,
		"亮橘、明黄搭配浅蓝，充满阳光般的明媚感。色彩明快、通透，带有强烈的温度感与生命力。",
		[]string{"明媚温暖","活力四射", "驱散阴霾", "向阳而生"},
		"把阳光装进屋子，让每一天都充满暖意。",
		},

	{
		3,
		"亲和",
		580,
		745,
		[]string{"有亲和力的", "活跃的"},
		[]int{22, 26},
		"你的审美非常有“人情味”。你偏爱柔软的织物与温暖的大地色系，希望靠近你的人和事物都能感受到如沐春风的舒适与随意。你拒绝冷冰冰的材质，更喜欢带有呼吸感的自然肌理。你的品味透着一种世俗的温馨与包容，让人觉得极具亲和力，没有距离感。",
		1,
		"橙黄、卡其与浅棕交织，温润无害。色彩饱和度适中，像秋天的落叶，带有一种天然的亲切感。",
		[]string{"温柔好客","平易近人" ,"拥抱感" ,"没有距离"},
		"没有距离感，只有让人想靠近的温暖与舒心。",
	},

	{
		4,
		"开放",
		440,
		995,
		[]string{"开朗的", "轻松的", "开放的"},
		[]int{21, 32, 43, 56},
		"你讨厌被束缚的感觉，空间对你而言应该是自由流动的。你偏爱通透的格局、大面积的落地窗，以及活泼的撞色搭配。家具的摆放不遵循死板的规则，而是随着你的心情变化。在这里，空气是流通的，思想是自由的，你可以随时拥抱变化与新鲜事物。",
		1,
		"亮橘、明黄搭配亮绿和浅蓝。色彩对比鲜明，视觉上非常通透，充满跳动的节奏感。",
		[]string{"开阔包容","自由呼吸","活力跳动","不设边界"},
		"打破空间的边界，让身心自由舒展与呼吸。",
	},

	{
		5,
		"朝气",
		150,
		1220,
		[]string{"有生气的", "朝气蓬勃的"},
		[]int{2, 5},
		"你的审美绝不沉闷，充满了勃勃的生机。你偏爱高饱和度的原色碰撞，喜欢色彩斑斓的艺术感。对你来说，生活应该是热烈且灿烂的，你容易被那些充满生命力、跳动着生命旋律的事物吸引。你的审美，就是一种充满不加掩饰的原始能量的表达。",
		1,
		"大面积的红、黄、蓝、绿碰撞，热烈且充满生机。色彩纯度极高，充满不加掩饰的原始能量。",
		[]string{"生机勃勃","热烈灿烂","能量爆棚","色彩张力"},
		"用强烈的色彩张力，唤醒空间的每一个细胞。",
		},

	{
		6,
		"华丽",
		440,
		1320,
		[]string{"绚丽的", "娇媚的", "华丽的"},
		[]int{3, 9, 11, 19, 89},
		"你偏爱丰盛且有底蕴的美。繁复的花纹、厚重的丝绒窗帘、复古的雕花家具，空间里充满了仪式感。你拒绝平庸，即使是日常的角落也要有精致的装饰。你的空间就像一场永不落幕的盛宴，散发着浓郁的复古气息和华丽的气场。",
		4,
		"玫红、亮黄与紫罗兰，极具视觉冲击力。色彩深沉且饱和，带有复古油画般的厚重感与光泽。",
		[]string{"繁华浓烈","尽情绽放","仪式感拉满","华丽复古"},
		"拒绝平庸，生活需要一场华丽的视觉盛宴。",
	},

	{
		7,
		"动感",
		150,
		1640,
		[]string{"充满活力的", "进取的"},
		[]int{6},
		"你的审美充满多巴胺。大面积的撞色、充满速度感的线条、波普风的艺术感，是你释放热情与活力的方式。你不喜欢一成不变的静态美，你更愿意用色彩和形状的跳跃，来展现你内心的节奏与激情，你的品味充满现代都市的动感与不羁。",
		3,
		"正红、明黄搭配深蓝与紫，节奏明快。色彩对比极其强烈，线条感与几何感在色彩中被放大。",
		[]string{"动感节奏","激情释放","波普风","拒绝沉闷"},
		"拒绝沉闷，用色彩碰撞释放内心的能量。",
	},

	{
		8,
		"热情",
		150,
		1850,
		[]string{"热烈的", "刺激的"},
		[]int{10, 95},
		"你是一个充满激情的人，你的审美也带着强烈的温度。你偏爱深沉极致的暖色调，甚至带有一些压迫感的红与黑。这种风格不仅不让人害怕，反而给人一种深沉的安全感和力量感。你欣赏坦荡、浓烈、如火一般真实的表达，极具感官刺激与张力。",
		3,
		"暗红、火橘与深黑，宛如燃烧的火焰。色彩极暗、极暖，给人带来强烈的视觉震撼。",
		[]string{"如火热烈","浓烈深沉","官感刺激","极致暖意"},
		"将如火的热情，深深烙印在空间的灵魂里。",
	},

	{
		9,
		"强力",
		150,
		2080,
		[]string{"精力旺盛的", "动感的"},
		[]int{1, 130},
		"你偏爱带有绝对力量感的美。厚重的材质、硬朗的线条、带有粗粝感的表面，都是你的心头好。你不追求表面的精致，而是欣赏那种历经沧桑却依然坚固的质感。在你的审美里，你能感受到一种无人能敌的强大气场，仿佛可以抵御外界的一切风浪。",
		3,
		"深砖红、深棕与纯黑。色彩极深，压迫感与力量感并存，带有强烈的男性化特质与硬核感。",
		[]string{"硬核力量","坚不可摧","气场全开","沉稳厚重"},
		"用深沉的暗色调，构筑无人能敌的强大气场。",
	},

	{
		10,
		"艳丽",
		510,
		1640,
		[]string{"魅惑的"},
		[]int{29, 20},
		"你拒绝低调，你的审美就是要夺人眼球，喜欢有仪式感的生活。你偏爱玫红、正红，辅以深色调压阵，张扬而不轻浮。你不害怕他人的目光，因为你本身就是人群中的绝对主角。你欣赏充满魅惑的都市感和高饱和度的色彩，展现出你对生活的绝对掌控与自信。",
		4,
		"玫粉、正红与深灰交织。色彩饱和度高，带有强烈的张力和装饰感，有仪式感。",
		[]string{"极致张扬","魅惑夺目","绝对主角","毫无掩饰"},
		"毫不掩饰的张力，在哪里都是绝对的视觉焦点。",
	},

	{
		11,
		"豪华",
		510,
		1960,
		[]string{"豪华的", "富于装饰的"},
		[]int{13, 91, 93, 99},
		"你的审美带有顶级的高级感。你偏爱厚重的实木、深色的皮革与暗金色的金属点缀。你追求的不是年轻活泼，而是沉淀出一种强大的财富感与权力感。你的品味经过精雕细琢，沉稳奢华，展现出一种历经岁月洗礼后的尊贵与从容。",
		4,
		"纯黑打底，点缀暗金、深酒红。色彩不仅深，还带有金属的光泽感，显得非常昂贵且克制。",
		[]string{"奢华厚重","权力象征","经典尊贵","沉稳奢华"},
		"用最厚重的质感，沉淀出岁月不败的尊贵。",
	},

	{
		12,
		"充实",
		810,
		1640,
		[]string{"充实的", "深邃的"},
		[]int{12, 81, 103, 110, 86, 92, 94},
		"你的审美充满了丰富的层次与细节。你偏爱深褐、墨绿等厚重且带有历史感的色彩，喜欢各种元素与器物的堆叠。你不喜欢空洞乏味，生活里每一处都要有主人的心血与故事。这种充实感带给你极大的心理安全感，让你觉得生活是丰盈的。",
		4,
		"深褐、暗红、墨绿与藏青。色彩饱满且丰盛，像色彩浓郁的油画，带着深沉的历史底蕴。",
		[]string{"丰盛满足","底蕴深厚","精神富足","层次丰富"},
		"被丰富的质感包裹，获得满满的安全与充实感。",
	},

	{
		13,
		"粗犷",
		510,
		2280,
		[]string{"粗犷的", "健壮的", "坚韧的"},
		[]int{112, 115, 96, 105},
		"你欣赏不加修饰的原始力量。做旧的皮革、粗大的木纹、铁艺铆钉，你不受驯服的审美里，充满了粗粝但真实的野性之美。你不在乎事物是否完美无瑕，反而更喜欢那些带有做旧痕迹的纹理。你的品味有一种桀骜不驯的生命力，充满原始的张力。",
		5,
		"深砖红、黑褐、深灰。带着泥土与生皮的气息，色彩沉重且斑驳，有一种未开化的野性美。",
		[]string{"原始粗粝","野性不羁","真实力量","不加修饰"},
		"不加修饰的粗粝，才是最具生命力的真实表达。",
	},

	{
		14,
		"动人",
		810,
		185,
		[]string{"甜美的", "楚楚动人的"},
		[]int{41, 50},
		"你的审美是极其温柔、甚至带有一丝娇弱的。你偏爱轻柔的粉色、柔紫与浅灰，喜欢纱幔、毛绒等轻盈柔软的材质。你不喜欢任何攻击性，仿佛是一个易碎的梦境。你容易被那些触动内心柔软一角的事物打动，展现出最为敏感和浪漫的一面。",
		6,
		"浅粉、柔紫与灰白。色彩明度高、纯度低，如梦似幻，像清晨的雾气，带着柔和的晕染感。",
		[]string{"温柔娇弱","梦幻诗意","惹人怜爱","轻盈柔软"},
		"用最轻柔的色调，触动内心最柔软的一角。",
	},

	{
		15,
		"浪漫",
		1440,
		185,
		[]string{"清纯的", "浪漫的"},
		[]int{39, 49},
		"你的骨子里是个浪漫主义者。你喜欢轻盈的质感、梦幻的渐变光晕与流线型的设计。比起实用主义，你更愿意为情绪价值和氛围感买单。在你的审美里，你可以毫无顾忌地拥抱感性，享受一个人的诗意时光。对你来说，浪漫就是生活的最高仪式。",
		6,
		"淡粉、鹅黄、水蓝与浅紫的渐变交融。色彩如同马卡龙般甜美，带有极强的轻盈感与呼吸感。",
		[]string{"轻盈诗意","浪漫满屋","情绪价值","唯美梦幻"},
		"比起实用，你更愿意为浪漫和氛围感买单。",
	},

	{
		16,
		"娇美",
		1160,
		745,
		[]string{"精美的", "抒情的", "端庄的"},
		[]int{59, 60},
		"你偏爱一种细腻到极致的柔美。低饱和的灰粉、藕粉色，搭配精致的材质，让你的空间散发着一种如兰花般的气质。你拒绝粗制滥造，喜欢精致的细节和优雅的线条。在这个空间里，一切都显得那么美好、娇嫩，仿佛时光都被温柔以待。",
		8,
		"低饱和的灰粉、藕粉与浅紫。色彩极其雅致细腻，不甜腻，带有一种高级的灰度与肌肤般的质感。",
		[]string{"娇柔细腻","精致柔美","气质如兰","优雅克制"},
		"不显示出的不张扬的柔美，散发着细腻入微的高级感。",
		},

	{
		17,
		"细致",
		1490,
		745,
		[]string{"细致的", "有品位的"},
		[]int{51, 71, 79},
		"你是一个彻头彻尾的细节控。空间里极度的柔和，浅灰紫、灰蓝与灰粉色交织，没有任何刺眼的元素。你讨厌杂乱无章，喜欢一丝不苟的秩序美。你的挑剔与完美主义，都藏在不易察觉的收口与软装搭配里。在这里，一切都是精准且舒适的。",
		8,
		"浅灰紫、灰蓝与灰粉色。灰度极高，极度柔和，像蒙上了一层薄雾，充满内敛的优雅。",
		[]string{"细节控","敏感细腻","克制的美","完美主义"},
		"将所有的挑剔与完美，都藏在不易察觉的细节里。",
	},

	{
		18,
		"优雅",
		1160,
		1095,
		[]string{"女性化的", "幽雅的", "优雅的", "华美的"},
		[]int{40, 69, 70, 80, 90},
		"你的审美有一种岁月不败的端庄美。流畅的弧线、高级的莫兰迪色调，透着不张扬的贵气。你不追求最新的潮流，而是青睐那些经典、耐看的质感与款式。一切都恰到好处，得体而温柔。你的品味有一种从容不迫的岁月静好。",
		8,
		"从米白到浅褐灰的过渡。色彩平和且高级，没有强烈的冷暖倾向，带来极其稳定的视觉感受。",
		[]string{"从容不迫","岁月静好","得体高级","经典耐看"},
		"不争不抢，在温润的色调中展现从容的优雅。",
		},

	{
		19,
		"上品",
		1450,
		1185,
		[]string{"精美的"},
		[]int{48, 78},
		"你追求极致的品质与克制。纯黑、浅灰与冷白，极简的线条，在你的审美里占据了主导。你抛弃了一切繁杂的装饰，只留下经得起推敲的上乘品质。你的品味极度理性、冷感且高级，展现出一种不被世俗干扰的极致追求。",
		8,
		"纯黑、浅灰、冷白与灰蓝。极度理性克制，色彩对比分明，充满现代主义的冷峻感。",
		[]string{"冷感高级","极简主义","品质至上","理性克制"},
		"抛弃一切繁杂，只留下经得起推敲的上乘品质。",
	},

	{
		20,
		"自然",
		810,
		1220,
		[]string{"自然的", "朴素的", "田园的"},
		[]int{54, 63, 64, 74, 83},
		"你的骨子里有大地情结。你偏爱生机勃勃的绿色、充满肌理的木质。在你的审美里，呼吸感是第一位的，让你随时与自然同频。你喜欢阳光透过树叶洒下的光影，向往返璞归真的生活状态，追求内心的平静与生机。",
		7, 
		"各种层次的浅绿、黄绿与灰绿交织。色彩自然、舒适，像漫步在清晨的森林，充满负氧离子。",
		[]string{"生机盎然","返璞归真","森系呼吸","大地情结"},
		"把大自然搬回家，让空间充满会呼吸的绿意。",
	},

	{
		21,
		"休闲",
		810,
		745,
		[]string{"休闲的", "舒适的"},
		[]int{42, 53},
		"你追求毫无用力感的松弛。你的审美不需要被塞满，哪怕只是一抹卡其色与米黄的搭配，就能让你彻底放松。你不喜欢过度包装，更喜欢卸下防备、毫无压力的慵懒时光，做最真实的自己。",
		7,
		"卡其、米黄、浅灰与深灰的经典搭配。色彩温和舒适，不挑人，带有极强的包容感与日常感。",
		[]string{"慵懒随性","无压放松","舒适至上","毫无用力感"},
		"卸下所有的防备，享受毫无用力感的慵懒时光。",
	},

	{
		22,
		"温和",
		810,
		455,
		[]string{"温和的", "安宁的", "温柔的", "家居的"},
		[]int{52, 61, 62},
		"你的审美像一个温暖的拥抱。温润的奶茶色、燕麦色，让你每次接触都能感受到如沐春风的治愈。你偏爱柔软的质感和圆润的线条，没有任何尖锐的棱角。你的品味能够抚平所有的焦躁与疲惫，让身心得到最深度的放松。",
		7,
		"燕麦、卡其、浅棕与暖灰。色彩柔和且包容，带有温度，像冬日里的一杯热饮，极其治愈。",
		[]string{"如沐春风","柔软包容","治愈暖意","温润如玉"},
		"像一杯温热的奶茶，抚平所有的焦躁与疲惫。",
	},

	{
		23,
		"惬意",
		1440,
		455,
		[]string{"惬意的", "水灵灵的"},
		[]int{36, 45, 65, 44, 55},
		"你的审美给人一种悠然自得的舒适感。自然的浅草绿、灰绿与米白色组合，让你仿佛置身于安静的田园。在你的世界里，连时间都愿意放慢脚步。你不喜欢被打扰，只喜欢在自己的小天地里，享受自在呼吸的每一刻。",
		7,
		"浅草绿、灰绿与米白色。色彩自然、和谐，不刺眼，带有一种田野般的宁静与放松感。",
		[]string{"自在呼吸","宁静闲适","悠然自得","慢节奏"},
		"在这里，连时间都愿意放慢脚步。",
		},

	{
		24,
		"新鲜",
		1710,
		745,
		[]string{"鲜活的"},
		[]int{4, 34, 66},
		"你的审美如沐春风。通透的材质、明快的蓝绿调，这里没有压抑，只有绝对的轻盈与干净。你偏爱高亮度的色彩，仿佛清晨的第一口新鲜空气，清澈且提神，让你随时保持一种清爽的活力。",
		7,
		"柠檬黄绿、薄荷绿与青蓝。色彩明快、清爽，带有极强的透明感与活力，像夏日的冰镇气泡水。",
		[]string{"清爽通透","氧气感","活力清晨","干净轻盈"},
		"仿佛清晨的第一口新鲜空气，清澈且提神。",
	},

	{
		25,
		"静妙",
		1710,
		1105,
		[]string{"安静的", "精致的"},
		[]int{58, 75, 85, 122},
		"你享受有距离感的松弛。清冷的灰紫色调，不需要太多色彩。你可以保持独立思考，享受静谧的孤独。你的审美带有一种寂静微妙的美感，情绪内敛。这是你与自己内心深度对话的方式，清冷且自持。",
		9,
		"灰紫、灰蓝与灰白。带着疏离的美感，色彩微冷且低饱和，像蒙着一层薄薄的冷雾。",
		[]string{"寂静微妙","情绪内敛","清冷自持","独立思考"},
		"在安静微妙的氛围中，与自己的内心深度对话。",
	},

	{
		26,
		"洗练",
		1810,
		1465,
		[]string{"洗练的", "都市气息的"},
		[]int{57, 67, 68},
		"你的空间里藏着不羁的趣味。复古的深冷色调中，带着一些怀旧的物件与充满个性的摆件。你不喜欢循规蹈矩，更偏爱在深沉的底色里，加入一些出其不意的设计。在这里，审美是一场探索的游戏，充满了复古的趣味与个性。",
		9,
		"深墨绿、褐灰、藏蓝与黑。色彩厚重，带有复古的做旧感，给人一种充满故事的怀旧氛围。",
		[]string{"复古趣味","个性不羁","探索欲","出其不意"},
		"在深沉克制的底色里，藏着一颗爱玩的心。",
		},

	{
		27,
		"知性",
		1810,
		1745,
		[]string{"文化气息的", "知性的"},
		[]int{87, 76, 88},
		"你的审美安静恬静，透着一种高智感。布局谨慎克制，有着极强的内在秩序感，但绝不呆板。沉稳的中性色、透出一种潇洒与名士般的风流。你追求的是一种不费力的考究，在安静恬淡中透出骨子里的从容与自在。",
		9,
		"深灰、卡其、藏青与黑。内敛且充满智慧感，色彩不张扬，带有一种学者的严谨与沉稳。",
		[]string{"腹有诗书","理性克制","高智感","知性恬静"},
		"看似谨慎克制，实则充满内在的秩序与力量。",
		},

	{
		28,
		"风度",
		1450,
		1635,
		[]string{"质朴的", "风度翩翩的"},
		[]int{124, 125, 72, 84},
		"你偏爱低调且有教养的审美。内敛的大地冷色，灰绿与暗灰交织，不张扬的得体，在举手投足间尽显从容风度。你喜欢经典的款式，讲究材质的触感。在你的品味里，没有浮夸的装饰，只有一种历经世事后的从容不迫与绅士般的低调。",
		9,
		"灰绿、暗灰、卡其与黑。色彩低调且沉稳，带有大地般的踏实感，但整体色调偏冷，显得理智。",
		[]string{"低调内敛","绅士风度","从容不迫","经典质感"},
		"不张扬的得体，在举手投足间尽显从容风度。",
		},

	{
		29,
		"传统",
		1100,
		1905,
		[]string{"传统的", "潜心的"},
		[]int{82, 100, 101, 106, 104, 109},
		"你敬畏时间。你偏爱东方底蕴与古典的厚重感，胡桃木的温润、水墨的留白、深沉的色调，都是你的最爱。你的审美里充满了文化传承的痕迹，不追求华丽，只求内心的宁静与哲思。历久弥新的经典之美，才是你最高的审美追求。",
		10,
		"灰绿、土黄、暗棕与黑。带着岁月的沉淀，色彩如老旧的书画，极具文化厚度。",
		[]string{"古典底蕴","文化传承","历久弥新","沉淀之美"},
		"敬畏时间，欣赏充满文化底蕴的经典之美。",
	},

	{
		30,
		"坚实",
		1450,
		1905,
		[]string{"正统的", "坚实的"},
		[]int{98, 73, 102},
		"偏爱稳如泰山的材质与结构，橄榄绿、深灰与卡其色的搭配，给人极强的支撑感。你追求沉稳与理性的生活方式，不喜欢轻浮的变化。在这里，你能感受到一种坚实可靠的力量，仿佛可以抵御一切外界的侵扰。",
		11,
		"橄榄绿、深灰、卡其色。色彩踏实、稳重，具有泥土般的厚重与坚韧感。",
		[]string{"稳如泰山","坚实可靠","沉稳理性","避风港"},
		"用沉稳的色彩与结构，构筑坚不可摧的避风港。",
		},

	{
		31,
		"考究",
		1810,
		2025,
		[]string{"考究的"},
		[]int{107, 117},
		"你的审美里，有一种不动声色的考究与纪律感，有一丝不苟的完美主义。你偏爱对称的网格排列、严丝合缝的逻辑。从浅石板灰到深炭灰的严密灰阶，充满理智的秩序美，自带一种哑光、醇厚的肌理感。精工细作，没有任何多余的装饰，每一处细节都经得起推敲，展现出极致的严谨与逻辑。",
		11,
		"从浅石板灰到深炭灰。色彩极度理性、规整，它拒绝了刻板的西装革履，看似漫不经心，实则有着极高的质感底线。",
		[]string{"精工细作","一丝不苟","完美逻辑","秩序美"},
		"严丝合缝的秩序美，是刻在骨子里的严谨。",
		},

	{
		32,
		"厚重",
		1000,
		2390,
		[]string{"厚重的"},
		[]int{119, 129, 114, 116, 120},
		"你的审美极具分量。极深的暗色调，暗红、深褐与纯黑，视觉上带来一种庄严与历史积淀。你不喜欢轻飘飘的设计，只有厚重的质感、沉稳的色彩，才能压得住阵脚。你的品味有一种不可撼动的权威感，展现出极强的气场与底蕴。",
		12,
		"暗红、深褐、纯黑与深蓝。色彩极暗，视觉分量极重，给人一种极其庄严、肃穆的感受。",
		[]string{"庄严厚重","历史积淀","绝对压阵","权威感"},
		"用极具分量的暗色，彰显不可撼动的权威感。",
	},

	{
		33,
		"格调",
		1450,
		2280,
		[]string{"有格调的", "坚定的", "正宗的"},
		[]int{111, 113, 126},
		"你有着卓绝的品味与独立的审美。你不喜欢随波逐流，偏爱冷峻的高级灰、深灰与暗紫的搭配。你的审美充满艺术气息，可能是一幅抽象画，或是一件具有设计感的雕塑。每一个细节都在彰显着你独一无二的高级格调。",
		12,
		"深灰、炭黑、暗紫与藏蓝。充满艺术品味，色彩极具张力却又被极好地克制在深冷的基调中。",
		[]string{"品味卓绝","独立审美","高级冷感","艺术气息"},
		"拒绝随波逐流，只展现独一无二的高级格调。",
	},

	{
		34,
		"正式",
		1810,
		2280,
		[]string{"新鲜的", "肃穆的", "正式的", "高尚的"},
		[]int{118, 127, 128},
		"你的审美散发着权威感与专业度。笔挺的线条、深色厚重的质感、对称的布局，这里是你展现边界感的领地。你偏爱纯黑、深灰与藏蓝，极度克制。你的品味随时准备好迎接一场重要的对话，展现出无懈可击的得体与严谨。",
		13,
		"纯黑、深灰、藏蓝与暗紫。极度克制专业，像一套高级定制的西装，笔挺且充满力量。 ",
		[]string{"严谨专业","边界感","权威气场","无懈可击"},
		"用无懈可击的得体，随时准备好迎接重要对话。",
		},

	{
		35,
		"简洁",
		2190,
		375,
		[]string{"清冷的", "清雅的"},
		[]int{38, 46},
		"你的审美有一种去繁就简的利落。你偏爱深蓝与灰白的搭配，线条干净，没有任何多余的装饰。你追求高效极简的方式，喜欢清爽的视觉感。你能保持头脑的清醒与专注，所有的事物都有其功能，绝不拖泥带水。",
		14,
		"深蓝、灰蓝、浅蓝与白色。干净且利落，色彩对比清晰，带有极强的现代感与秩序感。",
		[]string{"去繁就简","清爽利落","高效极简","清晰专注"},
		"剔除一切多余，让空间回归最本质的功能与清爽。",
	},

	{
		36,
		"清净",
		2410,
		375,
		[]string{"清净的", "清爽的"},
		[]int{27, 47, 121},
		"你对“净”有极高要求。大面积的留白、极浅的冰蓝与水蓝色，能让你瞬间大脑清空。你拒绝嘈杂与拥挤，渴望在纷扰的世界中保持一份极致的透明与干净。在你的审美里，心无旁骛，享受绝对的清净。",
		14,
		"极浅的冰蓝、水蓝与白色。极致透明干净，像冰川融水，带来极度清爽与平静的视觉感受。",
		[]string{"空灵纯净","极致清透","心无旁骛","拒绝嘈杂"},
		"纯净如冰川，让大脑在此刻彻底清空归零。",
	},

	{
		37,
		"青春",
		2190,
		905,
		[]string{"青春洋溢的", "轻快的"},
		[]int{17, 18, 37, 15, 24},
		"你的审美充满朝气。你偏爱高明度的亮蓝与黄绿，充满运动与活力。这里没有老气横秋的沉闷，只有跃动感。你喜欢轻松明快的氛围，一切都在告诉你：生活充满希望，用明快跃动的色彩，留住永不褪色的青春活力。",
		15,
		"亮蓝、黄绿、亮绿。充满运动与朝气，色彩明快、跳跃，带有极强的生命力与动感。",
		[]string{"朝气蓬勃","运动活力","青春跃动","充满希望"},
		"用明快跃动的色彩，留住永不褪色的青春活力。",
	},

	{
		38,
		"明快",
		2190,
		1285,
		[]string{"迅捷的", "运动的"},
		[]int{8, 14, 7},
		"你偏爱一种理性且轻盈的舒适感。亮青蓝、水蓝与深蓝的清爽组合，让你觉得开朗明快。你做事干脆果断，不喜欢拖拖拉拉。你的品味通透与冷调的清新，让你时刻保持理智与高效，展现出一种明快利落的生活态度。",
		15,
		"亮青蓝、水蓝与深蓝。清爽的组合，色彩明亮且带有冷调的理智，给人极其通透、干净的感受。",
		[]string{"开朗明快","干脆果断","理性轻盈","高效利落"},
		"带着冷调的通透，呈现出一种明快利落的舒适感。",
		},

	{
		39,
		"先进",
		2290,
		1745,
		[]string{"革新的", "进步的", "敏锐的"},
		[]int{16, 28, 108},
		"你是个硬核的极客。你的审美内核是对前沿科技的纯粹信仰。你偏爱这组色彩中蕴含的理性与克制，孔雀蓝与深黑的搭配，是你对未来世界的理性探索。你喜欢智能与科技材质，渴望的不仅是视觉的震撼，更是那种由极致科技感带来的、充满力量与掌控力的先锋体验。",
		16,
		"孔雀蓝、深蓝、青绿与黑。这组色彩的碰撞，自带一种高技派的冷光与金属肌理。深蓝与青绿如同未来都市的玻璃幕墙，孔雀蓝与黑则像极了太空舱内的全息投影。色彩深邃且极具张力，展现出一种毫无杂念的机械美感。",
		[]string{"前沿科技","赛博未来","极客先锋","智能生活"},
		"充满未来主义的冷光质感，像一艘星际飞船。",
		},

	{
		40,
		"技术",
		2190,
		2025,
		[]string{"精确的", "现代化的", "人工的"},
		[]int{77, 97, 123},
		"你偏爱带有工业逻辑的审美。你迷恋金属的冷硬与精密仪器的质感，纯黑、深灰与银白色是你的主色调。功能至上，没有任何多余的装饰，有着德国式的严谨与踏实。在你的品味里，一切都以效率和逻辑为先，冷峻且硬核。",
		16,
		"纯黑、深灰与银白色。极致冷硬，像未经打磨的钢铁或精密加工的金属件，充满理性的光辉。",
		[]string{"硬核极客","工业逻辑","精密仪器","德国式严谨"},
		"没有多余装饰，处处透着精密仪器的冷峻与严谨。",
	},
}

func getRootBoxNum(boxNum int) int {
	for _, item := range subBoxV3 {
		if item.Num == boxNum {
			return item.RootBox
		}
	}
	return 1
}

func getSubBox(boxNum int) []int {
	subBox := make([]int, 0)
	for _, item := range subBoxV3 {
		if item.RootBox == boxNum {
			subBox = append(subBox, item.Num)
		}
	}
	return subBox
}

var globalBoxV3 = []boxItemV3{
	{
		2,
		"可爱",
		250,
		670,
		[]string{"伶俐的"},
		[]int{2, 3, 21, 22, 30, 31, 23},
		[]int{7, 20},
		"明黄、橘粉、草绿、浅蓝。色彩明度高、纯度适中，像糖果一样甜美活泼。",
		[]string{"甜美软糯", "治愈亲和", "梦幻童趣"},
		"你的内心住着一个充满童话感的小孩。你对（圆润的线条、马卡龙色系（如蜜桃粉、婴儿蓝、鹅黄）、蓬松的材质）有着天然的偏爱。在审美上，你抗拒尖锐和冷漠，更倾向于用甜美、亲和、无害的视觉语言来表达自己。你追求的不仅是外表的萌趣，更是对世界保持一份天真与柔软的向往。",
		"拒绝尖锐，用圆润与甜美拥抱世界。",
	},
	{
		1,
		"闲适",
		130,
		1080,
		[]string{"田园的", "有亲和力的"},
		[]int{1, 10, 11, 12},
		[]int{25, 45},
		"暖黄、草绿、橘色、天蓝。色彩偏暖、自然，像阳光下的草地，让人感觉放松。",
		[]string{"慵懒自在", "亲和无压", "居家度假"},
		"你是一个追求“松弛感”的人。你的审美核心是“舒服自在”，偏爱（棉麻、藤编、原木等自然材质，喜欢宽松、无拘无束的剪裁和带着暖意的色彩）。你不喜欢被规则束缚，容易被阳光、微风、下午茶等慵懒的元素打动。在你眼里，最好的风格就是毫无用力感的自然流露。",
		"拒绝内耗，审美就是要绝对的舒服自在。",
	},
	{
		3,
		"动感",
		130,
		1680,
		[]string{"充满活力的"},
		[]int{0},
		[]int{19, 48},
		"正红、明黄、亮蓝、深紫。高饱和度原色与大色块碰撞，视觉节奏快，充满运动活力。",
		[]string{"活力碰撞", "高能冲击", "运动波普"},
		"你是一个充满活力和能量的人。你偏爱高饱和度的对比色（如红绿撞色、亮黄配黑）、波普风格的图案、运动感的剪裁。你的审美里有一种不安分的“冲劲”，你喜欢视觉冲击力强、有速度感和节奏感的设计。你觉得色彩和风格就应该用来释放内心的热情与活力，你觉得色彩可以疗愈心灵。",
		"拒绝沉闷，用强烈的色彩碰撞释放内心的能量。",
	},
	{
		4,
		"华丽",
		380,
		1680,
		[]string{"华丽的", "富于装饰的"},
		[]int{91, 92, 100},
		[]int{33, 36},
		"深酒红、暗金、深紫、墨绿。色彩明度极低，饱和度高，带有丝绒和黄金的厚重感。",
		[]string{"繁复丰盛", "复古华丽", "仪式感"},
		"你欣赏那种带有“丰盛感”和“复古底蕴”的美。你偏爱浓郁的色彩（如酒红、墨绿、藏金）、丝绒或金属的质感，以及带有繁复花纹的设计。你的审美不属于极简主义，你喜欢被精致且有重量的细节包裹，追求的是一种有仪式感、有历史沉淀的贵气与华丽。",
		"偏爱浓郁与质感，日常也要有华丽的仪式感。",
	},
	{
		5,
		"粗犷",
		380,
		2130,
		[]string{"粗犷的"},
		[]int{101},
		[]int{6},
		"深砖红、铁锈色、黑褐、深咖。色彩极暗、极重，带有泥土和做旧皮革的粗粝感。",
		[]string{"原始力量", "野性不羁", "真实厚重"},
		"你欣赏原始、野性，自然与不加修饰的力量感。你偏爱深棕、暗红、铁锈色，喜欢做旧皮革、粗花呢、岩石等带有耐磨属性的材质。你的审美有一种“不受驯服”的野性，你不喜欢过度精细的修饰，反而觉得那些粗糙的纹理、厚重的轮廓，才是真实的、有生命力的表达。",
		"拒绝过度修饰，青睐真实粗粝的原始力量。",
	},

	{
		6,
		"浪漫",
		650,
		620,
		[]string{"浪漫的"},
		[]int{32, 33, 34, 41, 42, 43, 44, 49, 50, 122},
		[]int{10, 27},
		"浅粉、丁香紫、鹅黄、薄荷绿。色彩极度轻盈、通透，带有水彩般的渐变与柔和感。",
		[]string{"轻盈梦幻", "氛围至上", "感性诗性"},
		"你是一个充满想象力和感受力的人。你偏爱轻盈飘逸的材质（如薄纱、蕾丝）、莫兰迪色或梦幻的渐变色。你的审美里有一种不切实际的“诗性”，你容易被流线、曲线和充满光影感的事物打动。你不追求实用主义，你更愿意为情绪价值和氛围感买单。",
		"比起实用，你更愿意为浪漫和氛围感买单。",
	},
	{
		7,
		"自然",
		650,
		870,
		[]string{"质朴的"},
		[]int{13, 20, 24, 25, 39, 40, 51, 52, 53, 54, 55, 59, 61, 62, 70, 82, 123},
		[]int{14, 40},
		"各种深浅的棕色、橄榄绿、卡其、泥土色。色彩仿佛直接取自大自然，质朴温润。",
		[]string{"有机大地", "生机平静", "返璞归真"},
		"你拥有很强的“大地情结”。你偏爱植物绿、燕麦色、泥土棕，喜欢一切带有肌理感和原始美感的材质。你的审美倾向于生机勃勃又平静的日常，比起人造的精致，你更欣赏那种经历时光洗礼的自然之美。你向往返璞归真的生活状态，追求内心的平静与生机。",
		"与自然共处，让生机自然流淌。",
	},
	{
		8,
		"雅致",
		960,
		1040,
		[]string{"端庄的", "优雅的"},
		[]int{4, 5, 14, 19, 29, 60, 63, 64, 69, 83, 84, 124, 125},
		[]int{12, 15},
		"低饱和度的浅灰粉、灰绿、浅咖与米白。色彩柔和，带有灰蒙蒙的质感，不刺眼。",
		[]string{"柔彩浪漫", "自然闲适", "松弛雅致"},
		"你偏爱一种“松弛的精致感”，但不追求甜腻夸张。你的审美更接近（低饱和的奶油白、雾粉、浅杏、鼠尾草绿与浅木色，喜欢留白、柔光和自然纹理）带来的舒适感。你容易被有温度、有呼吸感的美吸引，理想的状态不是刻意装饰，而是浪漫得不费力、自然又雅致地融入日常。",
		"不甜腻，浪漫有呼吸，自然又雅致。",
	},
	{
		9,
		"精致",
		1350,
		1150,
		[]string{"风度翩翩的"},
		[]int{6, 13, 15, 28, 65, 66, 68, 85, 86, 87, 89},
		[]int{1, 29},
		"纯黑、高级灰、藏蓝、暗绿。色彩极简克制，以无彩色为主，充满秩序感。 蒙的质感，不刺眼。",
		[]string{"知性洒脱", "利落高级", "完美主义"},
		"你的理想空间，是一个“藏着高级秩序感”的精神自留地。你偏爱饱和度不高、冷调亮色，你偏爱(颜色）你不喜欢浮夸的装饰堆砌，你追求的精致是“藏”在细节里的：考究的收口、触感极好的材质、精准的灯光氛围》你的审美里有着极高的标准，你的精致不是珠光宝气的堆砌，而是克制、精准、每一处细节都经得起推敲的高级感。",
		"在潇洒自在的高智感空间里，做自己。",
	},
	{
		10,
		"古典",
		800,
		1680,
		[]string{"深邃的", "文化气息的"},
		[]int{9, 71, 72, 81, 90, 93, 99, 102, 103},
		[]int{21, 31},
		"做旧的卡其、燕麦色、暗红、褐灰色。色彩像褪色的老照片或复古壁纸，温暖且怀旧。",
		[]string{"复古温度", "经典怀旧", "人文故事"},
		"你更偏向于有“人情味”的复古感。你偏爱复古黄、暗红、做旧的金属，喜欢有年代感的器物和带有复古元素的穿搭。你的审美有一种怀旧的温度，你欣赏那些过去岁月里的经典设计，你希望用一种有故事感、有文化底蕴的视觉语言来装点生活。",
		"在复古的余温里，寻找有故事的经典之美。",
	},
	{
		11,
		"考究",
		1150,
		1780,
		[]string{"严谨的"},
		[]int{8, 73, 74, 75, 76, 77, 78, 79, 80, 88, 94, 95, 96, 97, 98, 126, 127},
		[]int{23, 26},
		"深灰蓝、炭灰、暗橄榄绿。色彩偏向冷调暗色，如同建筑图纸或精纺西装，严谨克制。",
		[]string{"理性精准", "秩序结构", "工匠精神"},
		"你更偏向于一种“理性的严谨”。你偏爱冷灰、藏蓝、纯黑，喜欢直线条、对称设计以及极其规整的排版或剪裁。你的审美带着一种学术派或工匠式的严谨，你注重材质的功能性与结构的合理性，你欣赏那种一丝不苟、绝对精准、充满秩序感的美学。",
		"严谨有理，迷恋绝对精准的秩序与结构。",
	},
	{
		12,
		"格调",
		860,
		2130,
		[]string{"有格调的", "独特的"},
		[]int{104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 128, 129, 130},
		[]int{8, 38},
		"暗红、墨绿、深棕、藏青。色彩仿佛老旧图书馆里的皮质沙发，沉稳且充满底蕴。",
		[]string{"历史沉淀", "庄重严谨", "人文厚度"},
		"你是一个敬畏时间与历史的人。喜欢独特的设计，你偏爱深色调（如勃艮第红、藏青、深橄榄绿），喜欢有结构感、有厚度、的设计。你的审美融合了古典的庄重与考究的严谨，你觉得经得起时间考验的美一定是充满沉淀的、有规矩的、带着人文厚度的。",
		"敬畏时间，欣赏充满规矩与沉淀的厚重之美。",
	},
	{
		13,
		"正式",
		1440,
		2100,
		[]string{"正统的"},
		[]int{106, 107},
		[]int{47},
		"深藏青、炭灰、黑色。色彩明度极低且纯度低，是最经典的商务西装色，权威稳重。",
		[]string{"权威力量", "专业得体", "气场强大"},
		"你偏好极具“权威感”和“专业感”的风格。你偏爱深黑、深灰、藏青等稳重色，喜欢极具结构感的设计。你的审美里有一种强大的气场，你觉得空间和色彩是用来展现力量、专业度和边界感的工具，你追求的是无懈可击的得体与气场。",
		"用稳重的轮廓和低调的色彩，构筑强大的气场。",
	},
	{
		14,
		"清爽",
		1590,
		730,
		[]string{"清净的"},
		[]int{26, 35, 36, 37, 38, 45, 46, 47, 48, 56, 57, 58, 121},
		[]int{28, 37},
		"水蓝色、薄荷绿、纯白。色彩明度高、冷感强，仿佛夏日微风或冰镇气泡水。",
		[]string{"干净通透", "明亮轻盈", "极简纯净"},
		"你偏爱那种“如沐春风”的干净感。你的审美极其纯净，偏爱蓝白调、透明材质、玻璃感以及极简的线条。你讨厌繁复和压抑，喜欢呼吸感强的视觉体验。你的审美就像夏日的微风或刚洗过的白衬衫，给人带来一种明亮、通透、毫无杂质的轻盈感。",
		"如微风拂面，用干净和通透治愈一切。",
	},
	{
		15,
		"青春",
		1650,
		1160,
		[]string{"青春洋溢的"},
		[]int{16, 17, 27, 67},
		[]int{17, 41},
		"灰蓝、冷绿、深水蓝，点缀小面积亮黄。色彩偏冷、灰度高，带有北欧的疏离与清净。",
		[]string{"清冷疏离", "北欧极简", "独立松弛"},
		"你追求的是一种“有距离感的松弛”。你偏爱冷灰色、雾霾蓝、冰川白，喜欢北欧极简风、利落的线条和克制的材质。你不喜欢喧闹，渴望在纷扰的世界中保持一份清冷和独立。你的闲适，是即使穿着最简单的冷淡风单品，也能散发出一种不费力的疏离感。",
		"保持一点距离感，在清冷中享受不费力的松弛。",
	},
	{
		16,
		"现代",
		1690,
		1690,
		[]string{"都市气息的", "革新的"},
		[]int{7},
		[]int{4, 35},
		"大面积黑、白、深灰，点缀极高饱和度的亮绿、明黄。视觉冲击力强，有科技感。",
		[]string{"前卫几何", "都市利落", "科技先锋"},
		"你有一种敏锐的“都市感”。你偏爱无彩色系（黑、白、灰）和冷色调，喜欢搭配极具视觉冲击力的高饱和亮色，喜欢几何图形、不对称设计和科技感材质。你的审美非常前瞻，你不喜欢怀旧，更愿意拥抱变化。你追求的是利落、高效、充满未来感和不设限的视觉风格。",
		"告别陈旧，用利落与几何拥抱未来感。",
	},
}

type SolutionItemV3 struct {
	BoxName string   `json:"box_name"`
	Images  []string `json:"images"`
}

func (c *Controller) GetColorbarListV3(ctx *gin.Context) {
	colorbars := c.service.GetIndexColorbar()

	c.ResponseSuccess(ctx, colorbars)
}

func (c *Controller) GetImageListV3(ctx *gin.Context) {
	gender := ctx.Query("gender")
	imageSource := globalImageV3

	imageData := make(map[string][]map[string]interface{})
	for _, category := range globalImageCategory {
		images := make([]map[string]interface{}, 0)
		for _, imageName := range imageSource {
			parts := strings.Split(imageName, "-")
			if len(parts) < 3 {
				continue
			}
			categoryID := cast.ToInt(parts[0])
			if categoryID != category.CategoryID {
				continue
			}
			genderPart := parts[1]
			if categoryID == 1 && gender == "男" && genderPart != "2" {
				continue
			}
			if categoryID == 1 && gender == "女" && genderPart != "1" {
				continue
			}

			images = append(images, map[string]interface{}{
				"id":           imageName,
				"url":          kcfg.GetString("app.global.host") + "/imgv3/" + imageName,
				"categoryName": imageCategoryIDToName(categoryID),
			})
		}
		imageData[category.CategoryEnglishName] = images
	}

	c.ResponseSuccess(ctx, imageData)
}

func (c *Controller) GetWordListV3(ctx *gin.Context) {
	words := getAllWordV3()
	c.ResponseSuccess(ctx, words)
}

type ColorbarDetailV3 struct {
	Num int    `json:"num"`
	URL string `json:"url"`
}

type AestheticDataRspV3 struct {
	AestheticDataRsp
	Tag                []string           `json:"tag"`
	Attitude           string             `json:"attitude"`
	ColorBars          []ColorbarDetailV3 `json:"colorbars"`
	Background         string             `json:"background"`
	LikedColorWords    []string           `json:"liked_color_words"`
	DislikedColorWords []string           `json:"disliked_color_words"`
	RefreshCount       int                `json:"refresh_count"`
}

func (c *Controller) GetUserAestheticDataListV3(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))

	resp, err := c.service.GetUserAestheticDataListV3(c.GetUserID(ctx), page, pageSize)
	if err != nil {
		c.ResponseError(ctx, 500, "获取数据失败: "+err.Error())
		return
	}

	c.ResponseSuccess(ctx, resp)
}

func (c *Controller) GetAestheticDataDetailV3(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		c.ResponseError(ctx, 400, "无效的ID参数")
		return
	}
	data, err := c.service.GetAestheticDataDetailV3(uint(id), c.GetUserID(ctx), false)
	if err != nil {
		c.ResponseError(ctx, 500, "获取数据失败: "+err.Error())
		return
	}
	c.ResponseSuccess(ctx, data)
}

func (c *Controller) CreateUserSolutionV3(ctx *gin.Context) {
	var req CreateSolutionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ResponseError(ctx, 400, "请求参数错误: "+err.Error())
		return
	}
	userID := c.GetUserID(ctx)

	aid, convErr := strconv.Atoi(req.AID)
	if convErr != nil || aid <= 0 {
		c.ResponseError(ctx, 400, "无效的aid参数")
		return
	}
	us, extra, createErr := c.service.CreateUserSolutionV3(userID, uint(aid), 0)
	if createErr != nil {
		c.ResponseError(ctx, 500, createErr.Error())
		return
	}
	c.ResponseSuccess(ctx, gin.H{"solution_id": us.ID, "refresh_count": extra.RefreshCount, "solution_list": buildSolutionItemsFromExtraV3(extra.Images)})
}

func (c *Controller) GetUserSolutionDetailV3(ctx *gin.Context) {
	sidStr := ctx.Query("solution_id")
	sid, err := strconv.Atoi(sidStr)
	if err != nil || sid <= 0 {
		c.ResponseError(ctx, 400, "无效的solution_id参数")
		return
	}

	userID := c.GetUserID(ctx)

	data, err := c.service.GetUserSolutionDetailV3(userID, uint(sid))
	if err != nil {
		c.ResponseError(ctx, 500, "获取方案详情失败: "+err.Error())
		return
	}

	c.ResponseSuccess(ctx, data)
}

func (s *Service) CreateUserSolutionV3(userID uint, aid uint, source int) (*UserSolution, *UserSolutionExtraV3, error) {
	var total int64
	if err := s.db.Model(&UserSolution{}).Where("user_id = ?", userID).Where("a_id = ?", aid).Count(&total).Error; err != nil {
		return nil, nil, err
	}
	if total > 0 {
		return nil, nil, fmt.Errorf("您已经对本报告生成过方案，请前往我的方案页面查看！")
	}
	var data AestheticData
	if err := s.db.Where("id = ? AND version = ?", aid, 3).First(&data).Error; err != nil {
		return nil, nil, fmt.Errorf("未找到对应的审美报告")
	}
	likedColors, likedColorBars := []int{}, []int{}
	likedAdjectives, likedImages := []string{}, []string{}
	_ = json.Unmarshal([]byte(data.LikedColors), &likedColors)
	_ = json.Unmarshal([]byte(data.LikedColorbars), &likedColorBars)
	_ = json.Unmarshal([]byte(data.LikedAdjectives), &likedAdjectives)
	_ = json.Unmarshal([]byte(data.LikedImages), &likedImages)
	_, primaryBox, secondaryBox, _ := buildAestheticSummaryV3(likedColors, likedColorBars, likedAdjectives, likedImages)
	extra, err := buildUserSolutionExtraV3(primaryBox.Num, secondaryBox.Num)
	if err != nil {
		return nil, nil, err
	}
	extraJSON, err := json.Marshal(extra)
	if err != nil {
		return nil, nil, err
	}
	us := &UserSolution{UserID: userID, AID: aid, Source: source, Extra: string(extraJSON), CreatedAt: time.Now()}
	if err := s.db.Create(us).Error; err != nil {
		return nil, nil, err
	}
	return us, extra, nil
}

// GetUserSolutionDetail 获取用户方案详情：通过solution_id查user_solutions拿到aid再取审美报告详情
func (s *Service) GetUserSolutionDetailV3(userID uint, solutionID uint) (*AestheticDataRspV3, error) {
	var us UserSolution
	if err := s.db.Where("id = ? AND user_id = ?", solutionID, userID).First(&us).Error; err != nil {
		return nil, err
	}
	detail, err := s.GetAestheticDataDetailV3(us.AID, userID, true)
	if err != nil {
		return nil, err
	}
	refreshCount := 0
	if us.Extra != "" {
		var extra UserSolutionExtraV3
		if err := json.Unmarshal([]byte(us.Extra), &extra); err == nil {
			if solutionList := buildSolutionItemsFromExtraV3(extra.Images); len(solutionList) > 0 {
				detail.SolutionList = solutionList
			}
			refreshCount = extra.RefreshCount
		}
	}
	detail.SolutionID = int(us.ID)
	detail.RefreshCount = refreshCount
	return detail, nil
}

// v3列表获取全部数据，而不是只获取version为3的数据
func (s *Service) GetUserAestheticDataListV3(userID uint, page, pageSize int) (*PageResponse, error) {
	var total int64
	var list []AestheticData

	if err := s.db.Model(&AestheticData{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, err
	}
	if err := s.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&list).Error; err != nil {
		return nil, err
	}

	result := make([]*AestheticDataRsp, 0, len(list))
	for k, v := range list {
		list[k].ColorImageURL = getColorImageURL(v.ColorImageURL)
		list[k].BoxImageURL = getBoxImageURL(v.BoxImageURL)

		likedColors, likedColorBars := []int{}, []int{}
		likedAdjectives, likedImages := []string{}, []string{}
		_ = json.Unmarshal([]byte(v.LikedColors), &likedColors)
		_ = json.Unmarshal([]byte(v.LikedColorbars), &likedColorBars)
		_ = json.Unmarshal([]byte(v.LikedAdjectives), &likedAdjectives)
		_ = json.Unmarshal([]byte(v.LikedImages), &likedImages)

		_, primaryBox, _, _ := buildAestheticSummaryV3(likedColors, likedColorBars, likedAdjectives, likedImages)
		comment := make([]string, 0, 1)
		if primaryBox.Comment != "" {
			comment = append(comment, primaryBox.Comment)
		}

		result = append(result, &AestheticDataRsp{
			AestheticData: list[k],
			Comment:       comment,
		})
	}

	return &PageResponse{List: result, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *Service) GetAestheticDataDetailV3(id, userID uint, showSolutionDetal bool) (*AestheticDataRspV3, error) {
	var data AestheticData
	if err := s.db.Where("id = ? AND version = ?", id, 3).First(&data).Error; err != nil {
		return nil, err
	}
	data.ColorImageURL = getColorImageURL(data.ColorImageURL)
	data.BoxImageURL = getBoxImageURL(data.BoxImageURL)
	likedColors, dislikedColors, likedColorBars := []int{}, []int{}, []int{}
	likedAdjectives, likedImages := []string{}, []string{}
	_ = json.Unmarshal([]byte(data.LikedColors), &likedColors)
	_ = json.Unmarshal([]byte(data.DislikedColors), &dislikedColors)
	_ = json.Unmarshal([]byte(data.LikedColorbars), &likedColorBars)
	_ = json.Unmarshal([]byte(data.LikedAdjectives), &likedAdjectives)
	_ = json.Unmarshal([]byte(data.LikedImages), &likedImages)
	likedLifeImageDesc, likedAreaImageDesc := make([]string, 0, len(likedImages)), make([]string, 0)
	for idx, imageName := range likedImages {
		likedLifeImageDesc = append(likedLifeImageDesc, getGlobalImageURLV3(imageName))
		if idx >= 4 {
			likedAreaImageDesc = append(likedAreaImageDesc, getGlobalImageURLV3(imageName))
		}
	}
	summary, primaryBox, secondaryBox, resultWord := buildAestheticSummaryV3(likedColors, likedColorBars, likedAdjectives, likedImages)
	rootTag, rootAttitude, rootcomment := primaryBox.Tag, primaryBox.Attitude, primaryBox.Comment
	comment := make([]string, 0, 1)
	if rootcomment != "" {
		comment = append(comment, rootcomment)
	}
	solutionList := make([]SolutionItem, 0)
	if showSolutionDetal && primaryBox.Num > 0 {
		solutionList = append(solutionList, SolutionItem{Icon: getSolutionIconV3(primaryBox.Num), Images: getSolutionImagesV3(primaryBox.Num)})
		if secondaryBox.Num > 0 && secondaryBox.Num != primaryBox.Num {
			solutionList = append(solutionList, SolutionItem{Icon: getSolutionIconV3(secondaryBox.Num), Images: getSolutionImagesV3(secondaryBox.Num)})
		}
	}
	isCollection, targetSolutionID, collectionTotal := 0, 0, int64(0)
	if err := s.db.Model(&UserCollection{}).Where("user_id = ?", userID).Where("a_id = ?", cast.ToInt(data.ID)).Count(&collectionTotal).Error; err == nil && collectionTotal >= 1 {
		isCollection = 1
	}
	var targetSolution UserSolution
	if err := s.db.Model(&UserSolution{}).Where("user_id = ?", userID).Where("a_id = ?", cast.ToInt(data.ID)).First(&targetSolution).Error; err == nil {
		targetSolutionID = int(targetSolution.ID)
	}
	background := getBackgroundURLV3(getRootBoxNum(primaryBox.Num))
	likedColorWords := buildTopColorWordsV3(likedColors, 6)
	dislikedColorWords := buildTopColorWordsV3(dislikedColors, 6)
	selectedColorBars := getColorBarDetailsV3(likedColorBars)
	
	return &AestheticDataRspV3{AestheticDataRsp: AestheticDataRsp{AestheticData: data, Comment: comment, LikedColorDesc: buildColorDescItemsV3(likedColors), DislikedColorDesc: buildColorDescItemsV3(dislikedColors), LikedAdjectiveDesc: likedAdjectives, LikedLifeImageDesc: likedLifeImageDesc, LikedAreaImageDesc: likedAreaImageDesc, Summary: summary, WordBaseOnColor: resultWord, IsCollection: isCollection, SolutionList: solutionList, TargetSolutionID: targetSolutionID}, Tag: rootTag, Attitude: rootAttitude, ColorBars: selectedColorBars, Background: background, LikedColorWords: likedColorWords, DislikedColorWords: dislikedColorWords}, nil
}

func getRootBoxExtra(boxNum int) ([]string, string, string) {
	if boxNum <= 0 {
		return []string{""}, "", ""
	}
	rootBox := getRootBoxNum(boxNum)
	for _, box := range globalBoxV3 {
		if box.Num == rootBox {
			return box.Tag, box.Attitude, box.Comment
		}
	}
	return []string{""}, "", ""
}

func getBackgroundURLV3(boxNum int) string {
	return kcfg.GetString("app.global.host") + "/background/" + cast.ToString(boxNum) + ".jpg"
}

type IndexColorBarRspItem struct {
	Num int    `json:"num"`
	URL string `json:"url"`
}

func (s *Service) GetIndexColorbar() []*IndexColorBarRspItem {
	rsp := make([]*IndexColorBarRspItem, 0)
	for _, v := range globalColorbar {
		rsp = append(rsp, &IndexColorBarRspItem{
			Num: v.Num,
			URL: kcfg.GetString("app.global.host") + v.URL,
		})
	}
	return rsp
}

type AestheticDataRequestV3 struct {
	Name            string   `json:"name" binding:"required"`                         // 姓名
	Gender          string   `json:"gender" binding:"required"`                       // 性别
	Age             int      `json:"age" binding:"required,min=1,max=120"`            // 年龄
	City            string   `json:"city" binding:"required"`                         // 所在城市
	Phone           string   `json:"phone" binding:"required"`                        // 手机号码
	LikedColors     []string `json:"liked_colors" binding:"required,min=1,max=10"`    // 喜欢的颜色
	DislikedColors  []string `json:"disliked_colors" binding:"required,min=1,max=5"`  // 讨厌的颜色
	LikedAdjectives []string `json:"liked_adjectives" binding:"required,min=1,max=3"` // 喜欢的形容词
	LikedColorBars  []string `json:"liked_colorbars" binding:"required,min=1,max=3"`  // 喜欢的颜色条
	LikedImages     []string `json:"liked_images" binding:"required,min=1,max=12"`    // 喜欢的图片
}

func (c *Controller) SaveAestheticDataV3(ctx *gin.Context) {
	var req AestheticDataRequestV3
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.ResponseError(ctx, 400, "请求参数错误: "+err.Error())
		return
	}

	// 本地串行化高开销的保存流程，避免瞬时高并发压垮当前服务进程。
	select {
	case c.saveAestheticDataLimiter <- struct{}{}:
		defer func() {
			<-c.saveAestheticDataLimiter
		}()
	case <-ctx.Request.Context().Done():
		c.ResponseError(ctx, 499, "请求已取消，请稍后重试")
		return
	}

	userID := c.GetUserID(ctx)
	data, err := c.service.SaveAestheticDataV3(userID, c.GetUserSource(ctx), &req)
	if err != nil {
		c.ResponseError(ctx, 500, "保存数据失败: "+err.Error())
		return
	}

	// 返回保存的数据
	c.ResponseSuccess(ctx, data)
}

func (s *Service) SaveAestheticDataV3(userID uint, source int, req *AestheticDataRequestV3) (*AestheticDataRsp, error) {
	// 获取用户信息
	var user User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}

	likedColorNum := make([]int, 0)
	for _, v := range req.LikedColors {
		// 如果没有#说明是色号，不需要转换
		if strings.Index(v, "#") == -1 {
			likedColorNum = append(likedColorNum, cast.ToInt(v))
		} else {
			// 如果有#说明是rgb值，需要转换
			likedColorNum = append(likedColorNum, rgbToNum(v))
		}
	}

	disLikedColorNum := make([]int, 0)
	for _, v := range req.DislikedColors {
		if strings.Index(v, "#") == -1 {
			disLikedColorNum = append(disLikedColorNum, cast.ToInt(v))
		} else {
			disLikedColorNum = append(disLikedColorNum, rgbToNum(v))
		}
	}
	likedColorbarsNum := make([]int, 0)
	for _, v := range req.LikedColorBars {
		likedColorbarsNum = append(likedColorbarsNum, cast.ToInt(v))
	}

	// 序列化数组为JSON字符串
	likedColorsJSON, err := json.Marshal(likedColorNum)
	if err != nil {
		return nil, err
	}

	dislikedColorsJSON, err := json.Marshal(disLikedColorNum)
	if err != nil {
		return nil, err
	}

	likedColorbarsJSON, err := json.Marshal(likedColorbarsNum)
	if err != nil {
		return nil, err
	}

	likedAdjectivesJSON, err := json.Marshal(req.LikedAdjectives)
	if err != nil {
		return nil, err
	}

	likedImagesJSON, err := json.Marshal(req.LikedImages)
	if err != nil {
		return nil, err
	}

	// 绘制颜色图片
	colorimg := DrawColorV3(likedColorNum, disLikedColorNum)
	// 绘制坐标图片
	boximg := DrawToBoxV3(req.LikedImages, likedColorNum, disLikedColorNum, req.LikedAdjectives)

	// 创建审美数据记录
	data := AestheticData{
		UserID:          userID,
		Name:            req.Name,
		Gender:          req.Gender,
		Age:             req.Age,
		City:            req.City,
		Phone:           req.Phone,
		LikedColors:     string(likedColorsJSON),
		DislikedColors:  string(dislikedColorsJSON),
		LikedColorbars:  string(likedColorbarsJSON),
		LikedAdjectives: string(likedAdjectivesJSON),
		LikedImages:     string(likedImagesJSON),
		ColorImageURL:   trimBasePath(colorimg),
		BoxImageURL:     trimBasePath(boximg),
		Source:          source,
		Version:         3, // 新版本使用3
	}

	// 保存数据
	if err := s.db.Create(&data).Error; err != nil {
		return nil, err
	}

	_, primaryBox, _, _ := buildAestheticSummaryV3(likedColorNum, likedColorbarsNum, req.LikedAdjectives, req.LikedImages)
	comment := make([]string, 0, 1)
	if primaryBox.Comment != "" {
		comment = append(comment, primaryBox.Comment)
	}

	// 返回保存的数据
	return &AestheticDataRsp{
		AestheticData:    data,
		ColorExplorImage: getColorImageURL(colorimg),
		BoxExplorImage:   getBoxImageURL(boximg),
		Comment:          comment,
	}, nil
}

var (
	renderIndexOnceV3  sync.Once
	boxByNumV3         = make(map[int]boxItemV3, len(globalBoxV3))
	subBoxByNumV3      = make(map[int]subBoxItemV3, len(subBoxV3))
	colorToBoxNumV3    = make(map[int]int)
	wordToBoxNumV3     = make(map[string]int)

	rootColorToBoxNumV3    = make(map[int]int)
	rootWordToBoxNumV3     = make(map[string]int)

	colorbarToBoxNumV3 = make(map[int]int)
)
func init() {
	for _, box := range globalBoxV3 {
		boxByNumV3[box.Num] = box
		for _, colorNum := range box.Colors {
			rootColorToBoxNumV3[colorNum] = box.Num
		}
		for _, word := range box.Words {
			rootWordToBoxNumV3[word] = box.Num
		}
	}

	for _, subbox := range subBoxV3 {
		fmt.Println("subbbbbb:", subbox)
		subBoxByNumV3[subbox.Num] = subbox
		for _, colorNum := range subbox.Colors {
			colorToBoxNumV3[colorNum] = subbox.Num
		}
		for _, word := range subbox.Words {
			wordToBoxNumV3[word] = subbox.Num
		}
		// colorbar与boxnum一一对应，都是1-40
		colorbarToBoxNumV3[subbox.Num] = subbox.Num
	}
}

func ensureRenderIndexesV3() {
	renderIndexOnceV3.Do(func() {
		/*boxByNumV3 = make(map[int]boxItemV3, len(globalBoxV3))
		subBoxByNumV3 = make(map[int]subBoxItemV3, len(subBoxV3))
		colorToBoxNumV3 = make(map[int]int)
		wordToBoxNumV3 = make(map[string]int)
		colorbarToBoxNumV3 = make(map[int]int)

		for _, box := range globalBoxV3 {
			boxByNumV3[box.Num] = box
			for _, colorNum := range box.Colors {
				rootColorToBoxNumV3[colorNum] = box.Num
			}
			for _, word := range box.Words {
				rootWordToBoxNumV3[word] = box.Num
			}
		}

		for _, subbox := range subBoxV3 {
			fmt.Println("subbbbbb:", subbox)
			subBoxByNumV3[subbox.Num] = subbox
			for _, colorNum := range subbox.Colors {
				colorToBoxNumV3[colorNum] = subbox.Num
			}
			for _, word := range subbox.Words {
				wordToBoxNumV3[word] = subbox.Num
			}
			// colorbar与boxnum一一对应，都是1-40
			colorbarToBoxNumV3[subbox.Num] = subbox.Num
		}*/
	})
}

func DrawToBoxV3(likedImages []string, likedColor, dislikedColor []int, words []string) string {
	ensureRenderIndexesV3()

	tempDir := "./"

	// 输入图片路径 (实际使用时请替换为实际图片路径)
	inputPath := filepath.Join(tempDir, "boxbase-6.jpg")

	// 输出图片路径
	outputPath := filepath.Join(tempDir, fmt.Sprintf("boximg/outputV3_%d_%d.jpg", time.Now().UnixNano(), rand.Intn(1000)+9000))

	backgroundImage, err := loadImageAsRGBA(inputPath)
	if err != nil {
		return ""
	}

	// 1.把图片合并到抽屉图

	// 3.把喜欢的颜色合并到抽屉图
	likedcolormap := make(map[int][]int, 0)
	for _, v := range likedColor {
		if boxNum, ok := colorToBoxNumV3[v]; ok {
			likedcolormap[boxNum] = append(likedcolormap[boxNum], v)
		}
	}
	for boxNum, v := range likedcolormap {
		box, ok := subBoxByNumV3[boxNum]
		if !ok {
			continue
		}

		startX := box.StartX
		startY := box.StartY
		for _, col := range v {
			// 画喜欢的颜色，x不变，y增加250
			curY := startY + 10
			r, g, b := numToRGB(col)
			drawSolidRectangleRGBA(backgroundImage, startX, curY, 100, 100, color.RGBA{R: r, G: g, B: b, A: 255})
			// 如果是多个颜色，x增加100
			startX = startX + 100
		}
	}

	// 4.把不喜欢的颜色合并到抽屉图
	dislikedcolormap := make(map[int][]int, 0)
	for _, v := range dislikedColor {
		if boxNum, ok := colorToBoxNumV3[v]; ok {
			dislikedcolormap[boxNum] = append(dislikedcolormap[boxNum], v)
		}
	}
	for boxNum, v := range dislikedcolormap {
		box, ok := subBoxByNumV3[boxNum]
		if !ok {
			continue
		}

		startX := box.StartX
		startY := box.StartY
		for _, col := range v {
			// 画不喜欢的颜色，x不变，y增加250
			curY := startY + 110
			r, g, b := numToRGB(col)
			drawCrossRGBA(backgroundImage, startX, curY, 100, 20, color.RGBA{R: r, G: g, B: b, A: 255})
			// 如果是多个颜色，x增加55
			startX = startX + 100
		}
	}

	// 把关键词合并到抽屉图
	wordmap := make(map[int][]string, 0)
	for _, v := range words {
		if boxNum, ok := wordToBoxNumV3[v]; ok {
			wordmap[boxNum] = append(wordmap[boxNum], v)
		}
	}
	for vnum, v := range wordmap {
		box, ok := subBoxByNumV3[vnum]
		if !ok {
			continue
		}

		startX := box.StartX
		startY := box.StartY
		curY := startY + 230
		tmpstring := strings.Join(v, ",")
		if err := drawLabelTextRGBA(backgroundImage, startX, curY, 60, tmpstring, color.RGBA{R: 86, G: 102, B: 169, A: 255}, "./msyhbd.ttc"); err != nil {
			return ""
		}
		// 使用freetype将文字写入图片overlap中
	}

	if err := saveRenderedImage(outputPath, backgroundImage); err != nil {
		return ""
	}
	return outputPath
}

func DrawColorV3(likedColorNum, disLikedColorNum []int) string {
	// 获取临时目录
	tempDir := "./"

	// 输入图片路径 (实际使用时请替换为实际图片路径)
	inputPath := filepath.Join(tempDir, "colorbase-4.jpg")

	// 输出图片路径
	outputPath := filepath.Join(tempDir, fmt.Sprintf("colorimg/outputV3_%d_%d.jpg", time.Now().UnixNano(), rand.Intn(1000)+9000))

	backgroundImage, err := loadImageAsRGBA(inputPath)
	if err != nil {
		return ""
	}

	for _, v := range likedColorNum {
		xstep := ((v - 1) % 10)
		ystep := (v - 1) / 10
		// 设置矩形参数
		x := 210 + xstep*87 // 矩形左上角x坐标
		y := 306 + ystep*88 // 矩形左上角y坐标
		width := 88         // 矩形宽度
		height := 88        // 矩形高度
		r, g, b := numToRGB(v)
		if ystep >= 12 {
			y = y + 15
		} else if ystep > 8 {
			y = y + 5
		} else if ystep > 6 {
			y = y + 2
		}

		// 画喜欢的颜色，使用矩形
		drawSolidRectangleRGBA(backgroundImage, x, y, width, height, color.RGBA{R: r, G: g, B: b, A: 255})
	}

	for _, v := range disLikedColorNum {

		xstep := ((v - 1) % 10)
		ystep := (v - 1) / 10
		// 设置矩形参数
		x := 210 + xstep*87 // 矩形左上角x坐标
		y := 306 + ystep*88 // 矩形左上角y坐标
		width := 88         // 三角形宽度
		r, g, b := numToRGB(v)
		if ystep >= 12 {
			y = y + 15
		} else if ystep > 8 {
			y = y + 5
		} else if ystep > 6 {
			y = y + 2
		}

		// 画讨厌的颜色，使用X
		drawCrossRGBA(backgroundImage, x, y, width, 20, color.RGBA{R: r, G: g, B: b, A: 255})
	}

	if err := saveRenderedImage(outputPath, backgroundImage); err != nil {
		fmt.Printf("处理图片时出错: %v\n", err)
		return ""
	}

	return outputPath
}
