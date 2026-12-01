// Command arraybench mendemokan slide 15: array of reference vs array of value.
//
// Di Java hari ini, Point[] adalah array berisi POINTER yang menyebar ke heap.
// Inilah yang mau diperbaiki Project Valhalla lewat "heap flattening".
// Di Go, []Point sudah flat sejak dulu — datanya berdampingan dalam satu blok.
//
// Program ini membandingkan tiga hal untuk jumlah data yang sama:
//
//  1. Memory footprint  — berapa byte yang benar-benar dipakai
//
//  2. Kecepatan iterasi — efek cache locality
//
//  3. Durasi GC         — berapa lama GC menelusuri isinya
//
//     go run ./cmd/arraybench
//     go run ./cmd/arraybench -n=20000000
//
// Catatan kejujuran data: array of pointer diukur dalam DUA kondisi.
// Yang "urut" adalah best-case yang jarang terjadi di aplikasi nyata; yang
// "acak" menggambarkan heap yang sudah lama dipakai. Lihat penjelasan di
// bawah output.
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"runtime"
	"time"
	"unsafe"
)

type Point struct{ X, Y int }

// iterRepeat: iterasi diulang beberapa kali, diambil yang tercepat, supaya
// hasilnya tidak gampang terganggu noise dari proses lain di laptop.
const iterRepeat = 5

func main() {
	n := flag.Int("n", 10_000_000, "jumlah elemen array")
	flag.Parse()

	fmt.Printf("Membandingkan []*Point vs []Point untuk %s elemen.\n\n", humanCount(*n))
	fmt.Printf("Ukuran satu Point   : %d byte (data mentahnya)\n", unsafe.Sizeof(Point{}))
	fmt.Printf("Ukuran satu *Point  : %d byte (pointer saja — datanya masih di tempat lain)\n\n",
		unsafe.Sizeof((*Point)(nil)))

	refSeq := benchRef(*n, false)
	refRnd := benchRef(*n, true)
	val := benchVal(*n)

	const format = "%-44s %12s %12s %12s\n"
	fmt.Printf(format, "LAYOUT", "MEMORY", "ITERASI", "DURASI GC")
	fmt.Println(dashes(84))
	fmt.Printf(format, "[]*Point  (reference, urut di heap)",
		humanBytes(refSeq.bytes), round(refSeq.iterate), round(refSeq.gc))
	fmt.Printf(format, "[]*Point  (reference, heap terfragmentasi)",
		humanBytes(refRnd.bytes), round(refRnd.iterate), round(refRnd.gc))
	fmt.Printf(format, "[]Point   (value, flattened)",
		humanBytes(val.bytes), round(val.iterate), round(val.gc))
	fmt.Println()

	fmt.Println("Cara membaca angkanya:")
	fmt.Printf("  • MEMORY   : %s → %s. Array of pointer bayar 8 byte pointer PLUS\n",
		humanBytes(refSeq.bytes), humanBytes(val.bytes))
	fmt.Println("               object terpisah untuk tiap elemen. Array of value cuma bayar datanya.")
	fmt.Println("               (Di Java bedanya lebih parah lagi — tiap object nambah header 12-16 byte.)")
	fmt.Println()
	fmt.Printf("  • ITERASI  : baris pertama (%s) itu BEST CASE yang jarang terjadi —\n", round(refSeq.iterate))
	fmt.Println("               semua Point kebetulan dialokasikan berurutan, jadi prefetcher CPU")
	fmt.Println("               masih sanggup menebak. Begitu heap terfragmentasi seperti aplikasi")
	fmt.Printf("               sungguhan, hasilnya jadi %s — sementara []Point tetap %s\n",
		round(refRnd.iterate), round(val.iterate))
	fmt.Println("               karena layout-nya memang selalu rapat.")
	fmt.Println()
	fmt.Printf("  • DURASI GC: ini bedanya paling jomplang (%s vs %s).\n",
		round(refSeq.gc), round(val.gc))
	fmt.Println("               []*Point berisi pointer, jadi GC WAJIB menelusuri semuanya.")
	fmt.Println("               []Point tidak berisi pointer sama sekali — GC cukup melewatinya.")
	fmt.Println()
	fmt.Println("  Inilah keuntungan yang sedang dikejar Java lewat value class (JEP 401).")
}

type measurement struct {
	bytes   uint64
	iterate time.Duration
	gc      time.Duration
}

// benchRef membangun array of pointer — setiap Point jadi object terpisah di heap.
// Kalau shuffle=true, urutan pointer diacak untuk meniru heap yang sudah
// terfragmentasi setelah aplikasi berjalan lama.
func benchRef(n int, shuffle bool) measurement {
	baseline := heapInUse()

	data := make([]*Point, n)
	for i := range data {
		data[i] = &Point{X: i, Y: i + 1}
	}
	bytes := heapInUse() - baseline

	if shuffle {
		// Seed tetap supaya hasilnya bisa diulang saat presentasi.
		rng := rand.New(rand.NewSource(42))
		rng.Shuffle(len(data), func(i, j int) { data[i], data[j] = data[j], data[i] })
	}

	total := 0
	iterate := fastestOf(iterRepeat, func() {
		for _, p := range data {
			total += p.X + p.Y // dereference: lompat ke lokasi lain di heap
		}
	})

	gc := timeGC(data)
	sinkInt = total
	return measurement{bytes: bytes, iterate: iterate, gc: gc}
}

// benchVal membangun array of value — datanya di-inline langsung dalam slice.
func benchVal(n int) measurement {
	baseline := heapInUse()

	data := make([]Point, n)
	for i := range data {
		data[i] = Point{X: i, Y: i + 1}
	}
	bytes := heapInUse() - baseline

	total := 0
	iterate := fastestOf(iterRepeat, func() {
		for _, p := range data {
			total += p.X + p.Y // baca berurutan, tanpa lompat ke mana-mana
		}
	})

	gc := timeGC(data)
	sinkInt = total
	return measurement{bytes: bytes, iterate: iterate, gc: gc}
}

// fastestOf menjalankan fn beberapa kali dan mengembalikan waktu tercepat.
func fastestOf(times int, fn func()) time.Duration {
	best := time.Duration(1<<63 - 1)
	for i := 0; i < times; i++ {
		start := time.Now()
		fn()
		if elapsed := time.Since(start); elapsed < best {
			best = elapsed
		}
	}
	return best
}

// timeGC mengukur durasi satu siklus GC penuh, dengan data masih hidup
// sehingga GC benar-benar harus menelusurinya.
func timeGC(keepAlive any) time.Duration {
	start := time.Now()
	runtime.GC()
	elapsed := time.Since(start)
	runtime.KeepAlive(keepAlive)
	return elapsed
}

func heapInUse() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

var sinkInt int

func round(d time.Duration) string {
	if d < time.Millisecond {
		return d.Round(time.Microsecond).String()
	}
	return d.Round(100 * time.Microsecond).String()
}

func humanCount(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1f juta", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1f ribu", float64(n)/1_000)
	default:
		return fmt.Sprintf("%d", n)
	}
}

func humanBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGT"[exp])
}

func dashes(n int) string {
	s := make([]byte, n)
	for i := range s {
		s[i] = '-'
	}
	return string(s)
}
