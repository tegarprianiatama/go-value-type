// Package escape berisi contoh-contoh kode yang menunjukkan keputusan
// escape analysis compiler Go: kapan sebuah value hidup di STACK, dan
// kapan dia "kabur" (escape) sehingga terpaksa dipindah ke HEAP.
//
// Cara melihat keputusan compiler:
//
//	go build -gcflags='-m' ./escape
//
// Semua fungsi di sini sengaja diberi //go:noinline supaya keputusan
// escape analysis-nya deterministik dan mudah didemokan. Tanpa noinline,
// compiler bisa meng-inline fungsinya dulu, lalu barulah menganalisis
// escape di scope pemanggil — hasilnya bisa berbeda. (Ketergantungan pada
// inlining inilah yang bikin escape analysis JIT Java rapuh, lihat slide 12.)
package escape

// Point adalah value type klasik: kecil, immutable, tanpa identity.
// Yang penting nilainya (X, Y), bukan "object yang mana".
type Point struct{ X, Y int }

// Sum dipanggil dengan value receiver — Point-nya disalin, bukan di-share.
func (p Point) Sum() int { return p.X + p.Y }

// ---------------------------------------------------------------------------
// KASUS 1 — Penyebab escape paling umum: mengembalikan POINTER ke local var
// ---------------------------------------------------------------------------

// NewHeap ESCAPE. Pointer ke p dikembalikan, jadi umur p melewati scope
// fungsi ini. Compiler wajib memindahkannya ke heap.
//
//	-m output:  moved to heap: p
//
//go:noinline
func NewHeap(x, y int) *Point {
	p := Point{X: x, Y: y}
	return &p
}

// NewStack TIDAK escape. Yang dikembalikan adalah salinan nilainya, bukan
// alamatnya. p hilang otomatis begitu fungsi selesai — 0 beban GC.
//
//go:noinline
func NewStack(x, y int) Point {
	p := Point{X: x, Y: y}
	return p
}

// ---------------------------------------------------------------------------
// KASUS 2 — Pointer lokal yang TIDAK escape tetap aman di stack
// ---------------------------------------------------------------------------

// SumViaLocalPointer memakai pointer, tapi pointer-nya tidak pernah keluar
// dari fungsi ini. Compiler cukup pintar untuk tetap menaruhnya di stack.
//
//	-m output:  &Point{...} does not escape
//
// Pelajaran: "pakai pointer" != "pasti heap". Yang menentukan adalah UMUR,
// bukan sintaks.
//
//go:noinline
func SumViaLocalPointer(x, y int) int {
	p := &Point{X: x, Y: y}
	return p.X + p.Y
}

// ---------------------------------------------------------------------------
// KASUS 3 — Escape karena disimpan ke state yang hidup lebih lama
// ---------------------------------------------------------------------------

// Sink adalah package-level variable: umurnya selama program hidup.
var Sink *Point

// EscapeToGlobal ESCAPE. p disimpan ke variable global, jadi dia harus
// tetap valid setelah fungsi ini selesai.
//
//go:noinline
func EscapeToGlobal(x, y int) {
	p := Point{X: x, Y: y}
	Sink = &p
}

// ---------------------------------------------------------------------------
// KASUS 4 — Escape karena di-cast ke interface
// ---------------------------------------------------------------------------

// EscapeViaInterface ESCAPE. Nilai konkret yang dibungkus interface{}
// butuh alamat, karena interface disimpan sebagai (type pointer, data pointer).
// Ini jebakan paling sering di Go: fmt.Println(p) pun bikin p escape.
//
//go:noinline
func EscapeViaInterface(x, y int) any {
	p := Point{X: x, Y: y}
	return p
}

// ---------------------------------------------------------------------------
// KASUS 5 — Escape karena ditangkap closure yang hidup lebih lama
// ---------------------------------------------------------------------------

// EscapeViaClosure ESCAPE. p ditangkap oleh closure yang dikembalikan, jadi
// nilainya harus tetap hidup setelah fungsi ini selesai — closure-nya
// dialokasikan di heap sambil membawa salinan p.
//
//	-m output:  func literal escapes to heap
//
//go:noinline
func EscapeViaClosure(x, y int) func() int {
	p := Point{X: x, Y: y}
	return func() int { return p.X + p.Y }
}

// ---------------------------------------------------------------------------
// KASUS 6 — Escape karena ukuran tidak diketahui saat compile
// ---------------------------------------------------------------------------

// SmallBufferStack TIDAK escape. Ukurannya konstan dan kecil, jadi compiler
// bisa memesan tempatnya langsung di stack frame.
//
//go:noinline
func SmallBufferStack() int {
	buf := make([]int, 16)
	for i := range buf {
		buf[i] = i
	}
	return len(buf)
}

// UnknownBufferHeap tetap ALOKASI HEAP. Ukurannya baru diketahui saat runtime,
// compiler tidak bisa memesan tempat di stack frame yang ukurannya harus tetap.
//
// Kasus menarik buat presentasi: di sini `-m` justru melaporkan
// "make([]int, n) does not escape", tapi benchmark tetap menunjukkan
// 1 allocs/op. Sebabnya: "does not escape" artinya nilainya tidak keluar dari
// scope — itu syarat perlu, bukan syarat cukup, untuk hidup di stack. Ukuran
// yang tidak diketahui saat compile tetap memaksa alokasi heap.
//
// Pelajarannya: `-m` menunjukkan ALASAN, benchmark menunjukkan HASIL.
// Selalu konfirmasi dengan `-benchmem`.
//
//go:noinline
func UnknownBufferHeap(n int) int {
	buf := make([]int, n)
	for i := range buf {
		buf[i] = i
	}
	return len(buf)
}
