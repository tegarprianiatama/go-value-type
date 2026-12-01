# go-value-type

Demo & benchmark: **value type vs pointer di Go** — kapan data hidup di stack
(0 beban GC), kapan "kabur" (escape) ke heap, dan dampak nyatanya ke alokasi,
cache, dan Garbage Collector.

## Struktur

```
.
├── cmd/main.go            # contoh dasar: loop return *Point (escape)
├── cmd/gcbench/           # benchmark alokasi heap & GC: *Point vs Point
├── cmd/arraybench/        # []*Point vs []Point: memori, iterasi, durasi GC
├── escape/escape.go       # 6 kasus escape analysis (dengan //go:noinline)
└── visual.html            # visualisasi interaktif (stack/heap, layout, GC)
```

## Konsep inti

- **Value type** (`Point`, `[]Point`): data langsung di tempatnya. Salinan
  independen, tidak ada pointer → GC tidak perlu menelusuri.
- **Pointer type** (`*Point`, `[]*Point`): data menunjuk ke lokasi lain di heap.
  Bisa escape, cache miss saat dereference, dan GC wajib menelusurinya.

Yang menentukan stack vs heap adalah **umur** value, bukan sintaks `&`.

## Menjalankan

```sh
# benchmark GC: return *Point vs return Point
go run ./cmd/gcbench

# hanya salah satu mode
go run ./cmd/gcbench -mode=heap
go run ./cmd/gcbench -mode=value

# lihat GC bekerja secara live
GODEBUG=gctrace=1 go run ./cmd/gcbench -mode=heap

# layout array: []*Point vs []Point
go run ./cmd/arraybench
go run ./cmd/arraybench -n=20000000
```

## Escape analysis

Lihat keputusan compiler via `-gcflags`:

```sh
go build -gcflags='-m' ./escape
```

Kasus yang dibahas di `escape/escape.go`:

| Kasus | Fungsi | Keputusan |
|-------|--------|-----------|
| 1 | `NewHeap` / `NewStack` | pointer keluar scope → heap / value → stack |
| 2 | `SumViaLocalPointer` | pointer lokal tak keluar → tetap stack |
| 3 | `EscapeToGlobal` | disimpan ke global → heap |
| 4 | `EscapeViaInterface` | dibungkus `any` → heap |
| 5 | `EscapeViaClosure` | ditangkap closure yg direturn → heap |
| 6 | `SmallBufferStack` / `UnknownBufferHeap` | ukuran compile-time vs runtime |

> `-m` menunjukkan **alasan**, benchmark menunjukkan **hasil**. `does not escape`
> adalah syarat perlu, bukan cukup. Selalu konfirmasi dengan `-benchmem`.

## Topik lanjutan (edge case)

Value type bukan selalu menang. Tiga hal yang perlu dipertimbangkan:

1. **Copy cost struct besar** — value di-pass *by value*, jadi struct besar (mis.
   > 128 byte atau berisi array besar) disalin di tiap panggilan. Di sini
   `*Point` bisa lebih murah daripada menyalin struct besar.

2. **Interior pointer / field reference** — struct dengan field berupa
   pointer/slice/map (`type User struct{ Tags []string }`) tetap tinggal di stack,
   tapi GC tetap harus memindai field pointer di dalamnya. "Value type" tidak
   otomatis berarti "bebas GC".

3. **Stack growth & stack copy** — stack goroutine fleksibel (mulai ~2KB, bisa
   tumbuh). Saat stack tumbuh, Go menyalin stack dan **menyesuaikan semua pointer**
   yang menunjuk ke dalamnya. Ini alasan pointer ke stack tetap valid.

## Visualisasi

Buka `visual.html` di browser:

```sh
start visual.html
```

Berisi: stack vs heap, peta memori nyata (alamat &amp; byte), layout `[]Point`
(flattened) vs `[]*Point` (scattered), tabel dampak GC, dan semua kasus escape.

## Ringkasan aturan

- Pakai **value** untuk struct kecil, thread-safe, dan ramah GC.
- Pakai **pointer** untuk struct besar, butuh mutasi data asli, atau shared state.

## Referensi

Dokumentasi resmi:

- Go Language Spec — https://go.dev/ref/spec
- Go GC Guide — https://go.dev/doc/gc-guide
- `runtime.MemStats` — https://pkg.go.dev/runtime#MemStats
- `runtime.KeepAlive` — https://pkg.go.dev/runtime#KeepAlive
- `unsafe.Sizeof` — https://pkg.go.dev/unsafe#Sizeof
- `testing` (benchmark & `-benchmem`) — https://pkg.go.dev/testing
- Compiler directives (`//go:noinline`, `-gcflags`) — https://pkg.go.dev/cmd/compile

Escape analysis & performa:

- Dave Cheney — "Escape analysis" — https://dave.cheney.net/2014/06/04/escape-analysis
- Go source: escape analysis (`cmd/compile/internal/escape`) — https://github.com/golang/go/blob/master/src/cmd/compile/internal/escape/escape.go
- Go Performance wiki — https://github.com/golang/go/wiki/Performance

Konteks lintas bahasa (dipakai di proyek ini):

- JEP 401: Value Classes (Java Valhalla) — https://openjdk.org/jeps/401
- Project Valhalla — https://openjdk.org/projects/valhalla/
