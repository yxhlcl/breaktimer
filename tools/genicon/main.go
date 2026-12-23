// 生成应用图标：青色时钟，输出 build/appicon.png 与 build/windows/icon.ico
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

const base = 256.0

func segDist(px, py, x1, y1, x2, y2 float64) float64 {
	dx, dy := x2-x1, y2-y1
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(px-x1, py-y1)
	}
	t := ((px-x1)*dx + (py-y1)*dy) / l2
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return math.Hypot(px-(x1+t*dx), py-(y1+t*dy))
}

// sample 返回该点在 256x256 设计坐标系下的 RGBA（0-1）。
func sample(x, y float64) (float64, float64, float64, float64) {
	cx, cy := 128.0, 128.0
	d := math.Hypot(x-cx, y-cy)

	// 外圈底盘
	if d > 121 {
		return 0, 0, 0, 0
	}
	// 底盘
	r, g, b, a := 28.0/255, 33/255.0, 43/255.0, 1.0

	// 青色表圈
	if d >= 88 && d <= 112 {
		r, g, b = 53/255.0, 208/255.0, 165/255.0
	}
	// 表圈内衬深色
	if d < 88 && d > 78 {
		r, g, b = 20/255.0, 24/255.0, 31/255.0
	}

	// 指针（分针向上，时针向右下）
	handW := 9.0
	if segDist(x, y, cx, cy, cx, 62) < handW && d < 90 {
		r, g, b = 238/255.0, 243/255.0, 249/255.0
	}
	if segDist(x, y, cx, cy, 178, 154) < handW && d < 90 {
		r, g, b = 238/255.0, 243/255.0, 249/255.0
	}
	// 中心圆点
	if d < 13 {
		r, g, b = 53/255.0, 208/255.0, 165/255.0
	}
	return r, g, b, a
}

func render(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := base / float64(size)
	const ss = 4
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px := (float64(x) + (float64(sx) + 0.5)/ss) * scale
					py := (float64(y) + (float64(sy) + 0.5)/ss) * scale
					cr, cg, cb, ca := sample(px, py)
					r += cr * ca
					g += cg * ca
					b += cb * ca
					a += ca
				}
			}
			n := float64(ss * ss)
			if a <= 0 {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(r / a * 255)),
				G: uint8(math.Round(g / a * 255)),
				B: uint8(math.Round(b / a * 255)),
				A: uint8(math.Round(a / n * 255)),
			})
		}
	}
	return img
}

func encodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		log.Fatal(err)
	}
	return buf.Bytes()
}

// buildICO 把多尺寸 PNG 打包成 ICO（Vista+ 支持 PNG 压缩条目）。
func buildICO(images [][]byte, sizes []int) []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, uint16(0))
	binary.Write(&buf, binary.LittleEndian, uint16(1))
	binary.Write(&buf, binary.LittleEndian, uint16(len(images)))

	offset := 6 + 16*len(images)
	for i, data := range images {
		size := sizes[i]
		dim := byte(size)
		if size >= 256 {
			dim = 0
		}
		buf.WriteByte(dim)
		buf.WriteByte(dim)
		buf.WriteByte(0)
		buf.WriteByte(0)
		binary.Write(&buf, binary.LittleEndian, uint16(1))
		binary.Write(&buf, binary.LittleEndian, uint16(32))
		binary.Write(&buf, binary.LittleEndian, uint32(len(data)))
		binary.Write(&buf, binary.LittleEndian, uint32(offset))
		offset += len(data)
	}
	for _, data := range images {
		buf.Write(data)
	}
	return buf.Bytes()
}

func main() {
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	var datas [][]byte
	for _, s := range sizes {
		datas = append(datas, encodePNG(render(s)))
	}

	if err := os.WriteFile("build/appicon.png", datas[len(datas)-1], 0o644); err != nil {
		log.Fatal(err)
	}
	ico := buildICO(datas, sizes)
	if err := os.WriteFile("build/windows/icon.ico", ico, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("图标已生成：build/appicon.png, build/windows/icon.ico (%d bytes)", len(ico))
}
