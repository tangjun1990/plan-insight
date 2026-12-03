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

	"1-2-1.webp",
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

	"2-1-1.webp",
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
}

var subBoxV3 = []subBoxItemV3{
	{
		1,
		"可爱",
		360,
		465,
		[]string{"可爱的", "孩子气的", "伶俐的"},
		[]int{31, 33, 35},
		"",
		2,
	},

	{
		2,
		"阳光",
		150,
		745,
		[]string{"阳光的", "愉快的"},
		[]int{23, 30, 25},
		"",
		1,
	},

	{
		3,
		"亲和",
		580,
		745,
		[]string{"有亲和力的", "活跃的"},
		[]int{22, 26},
		"",
		1,
	},

	{
		4,
		"开放",
		440,
		995,
		[]string{"开朗的", "轻松的", "开放的"},
		[]int{21, 32, 43, 56},
		"",
		1,
	},

	{
		5,
		"朝气",
		150,
		1220,
		[]string{"有生气的", "朝气蓬勃的"},
		[]int{2, 5},
		"",
		1,
	},

	{
		6,
		"华丽",
		440,
		1320,
		[]string{"绚丽的", "娇媚的", "华丽的"},
		[]int{3, 9, 11, 19, 89},
		"",
		4,
	},

	{
		7,
		"动感",
		150,
		1640,
		[]string{"充满活力的", "进取的"},
		[]int{6},
		"",
		3,
	},

	{
		8,
		"热情",
		150,
		1850,
		[]string{"热烈的", "刺激的"},
		[]int{10, 95},
		"",
		3,
	},

	{
		9,
		"强力",
		150,
		2080,
		[]string{"精力旺盛的", "动感的"},
		[]int{1, 130},
		"",
		3,
	},

	{
		10,
		"艳丽",
		510,
		1640,
		[]string{"魅惑的"},
		[]int{29, 20},
		"",
		4,
	},

	{
		11,
		"豪华",
		510,
		1960,
		[]string{"豪华的", "富于装饰的"},
		[]int{13, 91, 93, 99},
		"",
		4,
	},

	{
		12,
		"充实",
		810,
		1640,
		[]string{"充实的", "深邃的"},
		[]int{12, 81, 103, 110, 86, 92, 94},
		"",
		4,
	},

	{
		13,
		"粗犷",
		510,
		2280,
		[]string{"粗犷的", "健壮的", "坚韧的"},
		[]int{112, 115, 96, 105},
		"",
		5,
	},

	{
		14,
		"动人",
		810,
		185,
		[]string{"甜美的", "楚楚动人的"},
		[]int{41, 50},
		"",
		6,
	},

	{
		15,
		"浪漫",
		1440,
		185,
		[]string{"清纯的", "浪漫的"},
		[]int{39, 49},
		"",
		6,
	},

	{
		16,
		"娇美",
		1160,
		745,
		[]string{"精美的", "抒情的", "端庄的"},
		[]int{59, 60},
		"",
		8,
	},

	{
		17,
		"细致",
		1490,
		745,
		[]string{"细致的", "有品位的"},
		[]int{51, 71, 79},
		"",
		8,
	},

	{
		18,
		"优雅",
		1160,
		1095,
		[]string{"女性化的", "幽雅的", "优雅的", "华美的"},
		[]int{40, 69, 70, 80, 90},
		"",
		8,
	},

	{
		19,
		"上品",
		1450,
		1185,
		[]string{"精美的"},
		[]int{48, 78},
		"",
		8,
	},

	{
		20,
		"自然",
		810,
		1220,
		[]string{"自然的", "朴素的", "田园的"},
		[]int{54, 63, 64, 74, 83},
		"",
		7, 
	},

	{
		21,
		"休闲",
		810,
		745,
		[]string{"休闲的", "舒适的"},
		[]int{42, 53},
		"",
		7,
	},

	{
		22,
		"温和",
		810,
		455,
		[]string{"温和的", "安宁的", "温柔的", "家居的"},
		[]int{52, 61, 62},
		"",
		7,
	},

	{
		23,
		"惬意",
		1440,
		455,
		[]string{"惬意的", "水灵灵的"},
		[]int{36, 45, 65, 44, 55},
		"",
		7,
	},

	{
		24,
		"新鲜",
		1710,
		745,
		[]string{"鲜活的"},
		[]int{4, 34, 66},
		"",
		7,
	},

	{
		25,
		"静妙",
		1710,
		1105,
		[]string{"安静的", "精致的"},
		[]int{58, 75, 85, 122},
		"",
		9,
	},

	{
		26,
		"洗练",
		1810,
		1465,
		[]string{"洗练的", "都市气息的"},
		[]int{57, 67, 68},
		"",
		9,
	},

	{
		27,
		"知性",
		1810,
		1745,
		[]string{"文化气息的", "知性的"},
		[]int{87, 76, 88},
		"",
		9,
	},

	{
		28,
		"风度",
		1450,
		1635,
		[]string{"质朴的", "风度翩翩的"},
		[]int{124, 125, 72, 84},
		"",
		9,
	},

	{
		29,
		"传统",
		1100,
		1905,
		[]string{"传统的", "潜心的"},
		[]int{82, 100, 101, 106, 104, 109},
		"",
		10,
	},

	{
		30,
		"坚实",
		1450,
		1905,
		[]string{"正统的", "坚实的"},
		[]int{98, 73, 102},
		"",
		11,
	},

	{
		31,
		"考究",
		1810,
		2025,
		[]string{"考究的"},
		[]int{107, 117},
		"",
		11,
	},

	{
		32,
		"厚重",
		1000,
		2390,
		[]string{"厚重的"},
		[]int{119, 129, 114, 116, 120},
		"",
		12,
	},

	{
		33,
		"格调",
		1450,
		2280,
		[]string{"有格调的", "坚定的", "正宗的"},
		[]int{111, 113, 126},
		"",
		12,
	},

	{
		34,
		"正式",
		1810,
		2280,
		[]string{"新鲜的", "肃穆的", "正式的", "高尚的"},
		[]int{118, 127, 128},
		"",
		13,
	},

	{
		35,
		"简洁",
		2190,
		375,
		[]string{"清冷的", "清雅的"},
		[]int{38, 46},
		"",
		14,
	},

	{
		36,
		"清净",
		2410,
		375,
		[]string{"清净的", "清爽的"},
		[]int{27, 47, 121},
		"",
		14,
	},

	{
		37,
		"青春",
		2190,
		905,
		[]string{"青春洋溢的", "轻快的"},
		[]int{17, 18, 37, 15, 24},
		"",
		15,
	},

	{
		38,
		"明快",
		2190,
		1285,
		[]string{"迅捷的", "运动的"},
		[]int{8, 14, 7},
		"",
		15,
	},

	{
		39,
		"先进",
		2290,
		1745,
		[]string{"革新的", "进步的", "敏锐的"},
		[]int{16, 28, 108},
		"",
		16,
	},

	{
		40,
		"技术",
		2190,
		2025,
		[]string{"精确的", "现代化的", "人工的"},
		[]int{77, 97, 123},
		"",
		16,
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
	user, err := c.service.GetUserByID(userID)
	if err != nil {
		c.ResponseError(ctx, 500, "获取用户信息失败: "+err.Error())
		return
	}
	if !c.service.IsProActive(user) {
		c.ResponseError(ctx, 403, "您未开通pro版，请联系PLAN客服开通！")
		return
	}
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
	// Pro准入校验
	user, err := c.service.GetUserByID(userID)
	if err != nil {
		c.ResponseError(ctx, 500, "获取用户信息失败: "+err.Error())
		return
	}
	if !c.service.IsProActive(user) {
		c.ResponseError(ctx, 403, "您未开通pro版，请联系PLAN客服开通！")
		return
	}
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
	rootTag, rootAttitude, rootcomment := getRootBoxExtra(primaryBox.Num)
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
	inputPath := filepath.Join(tempDir, "boxbase-5.jpg")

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
		if boxNum, ok := rootColorToBoxNumV3[v]; ok {
			likedcolormap[boxNum] = append(likedcolormap[boxNum], v)
		}
	}
	for boxNum, v := range likedcolormap {
		box, ok := boxByNumV3[boxNum]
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
		if boxNum, ok := rootColorToBoxNumV3[v]; ok {
			dislikedcolormap[boxNum] = append(dislikedcolormap[boxNum], v)
		}
	}
	for boxNum, v := range dislikedcolormap {
		box, ok := boxByNumV3[boxNum]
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
		if boxNum, ok := rootWordToBoxNumV3[v]; ok {
			wordmap[boxNum] = append(wordmap[boxNum], v)
		}
	}
	for vnum, v := range wordmap {
		box, ok := boxByNumV3[vnum]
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
