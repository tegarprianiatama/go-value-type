// Command gcbench menunjukkan efek NYATA escape ke heap terhadap
// Garbage Collector: jumlah alokasi, berapa kali GC jalan, dan total
// pause GC — untuk beban kerja yang persis sama.
//
//	go run ./cmd/gcbench                 # jalankan dua-duanya, tampilkan perbandingan
//	go run ./cmd/gcbench -mode=heap      # hanya versi escape (return *Point)
//	go run ./cmd/gcbench -mode=value     # hanya versi value  (return Point)
//	go run ./cmd/gcbench -n=50000000     # ubah jumlah iterasi
//
// Untuk melihat GC bekerja secara live:
//
//	GODEBUG=gctrace=1 go run ./cmd/gcbench -mode=heap
//	GODEBUG=gctrace=1 go run ./cmd/gcbench -mode=value
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"go-value-type/escape"
)

type result struct {
	label    string
	duration time.Duration
	mallocs  uint64 // jumlah object yang dialokasikan di heap
	bytes    uint64 // total byte yang dialokasikan di heap
	numGC    uint32 // berapa kali GC dijalankan
	pause    time.Duration
	checksum int
}

func main() {
	mode := flag.String("mode", "both", "heap | value | both")
	n := flag.Int("n", 10_000_000, "jumlah Point yang diproses")
	flag.Parse()

	fmt.Printf("Memproses %s Point — beban kerja identik, hanya beda value vs pointer.\n\n",
		humanCount(*n))

	switch *mode {
	case "heap":
		printTable(runHeap(*n))
	case "value":
		printTable(runValue(*n))
	case "both":
		// Sengaja dijalankan berurutan dalam satu proses supaya kondisi
		// mesin (CPU state, heap awal) sedekat mungkin.
		heap := runHeap(*n)
		value := runValue(*n)
		printTable(heap, value)
		printVerdict(heap, value)
	default:
		fmt.Fprintf(os.Stderr, "mode tidak dikenal: %q (pilih heap, value, atau both)\n", *mode)
		os.Exit(1)
	}
}

// runHeap: setiap Point "kabur" ke heap karena yang dikembalikan pointer.
func runHeap(n int) result {
	return measure("❌ HEAP  (return *Point)", func() int {
		total := 0
		for i := 0; i < n; i++ {
			p := escape.NewHeap(i, i+1)
			total += p.X + p.Y
		}
		return total
	})
}

// runValue: Point tetap di stack karena yang dikembalikan nilainya.
func runValue(n int) result {
	return measure("✅ STACK (return Point)", func() int {
		total := 0
		for i := 0; i < n; i++ {
			p := escape.NewStack(i, i+1)
			total += p.X + p.Y
		}
		return total
	})
}

// measure menjalankan fn dan merekam selisih statistik memory & GC.
func measure(label string, fn func() int) result {
	// Bersihkan sisa-sisa run sebelumnya supaya angkanya adil.
	runtime.GC()

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	start := time.Now()
	checksum := fn()
	duration := time.Since(start)

	runtime.ReadMemStats(&after)

	return result{
		label:    label,
		duration: duration,
		mallocs:  after.Mallocs - before.Mallocs,
		bytes:    after.TotalAlloc - before.TotalAlloc,
		numGC:    after.NumGC - before.NumGC,
		pause:    time.Duration(after.PauseTotalNs - before.PauseTotalNs),
		checksum: checksum,
	}
}

func printTable(results ...result) {
	const format = "%-24s  %12s  %14s  %12s  %10s  %12s\n"
	fmt.Printf(format, "MODE", "WAKTU", "ALOKASI HEAP", "BYTE HEAP", "GC JALAN", "TOTAL PAUSE")
	fmt.Println(dashes(94))
	for _, r := range results {
		fmt.Printf(format,
			r.label,
			r.duration.Round(time.Millisecond),
			humanCount(int(r.mallocs)),
			humanBytes(r.bytes),
			fmt.Sprintf("%d x", r.numGC),
			r.pause.Round(time.Microsecond),
		)
	}
	fmt.Println()
}

func printVerdict(heap, value result) {
	fmt.Println("Kesimpulan:")
	fmt.Printf("  • Alokasi heap  : %s  →  %s\n",
		humanCount(int(heap.mallocs)), humanCount(int(value.mallocs)))
	fmt.Printf("  • GC dijalankan : %d x  →  %d x\n", heap.numGC, value.numGC)
	fmt.Printf("  • Total pause GC: %s  →  %s\n",
		heap.pause.Round(time.Microsecond), value.pause.Round(time.Microsecond))

	if value.duration > 0 {
		fmt.Printf("  • Kecepatan     : %.1fx lebih cepat tanpa mampir ke heap\n",
			float64(heap.duration)/float64(value.duration))
	}
	fmt.Println("\n  Object terbaik buat Garbage Collector adalah object yang GC nggak pernah tahu keberadaannya.")

	// Checksum dicetak sebagai bukti kedua versi menghitung hal yang sama.
	fmt.Printf("\n  (checksum heap=%d value=%d — beban kerjanya memang identik)\n",
		heap.checksum, value.checksum)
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
