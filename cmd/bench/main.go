package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"kumparan/internal/config"
	"kumparan/internal/database"
)

const (
	defaultJumlah   = 5_000_000
	defaultWorkers  = 4
	defaultParagraf = 4
	ukuranBatch     = 250_000
	rentangDetik    = 2 * 365 * 24 * 3600
	waktuTerbaru    = "2026-12-02 00:00:00+07"

	prefixArtikel    = "0193cccc-0000-7000-8000-"
	prefixAuthorTail = "0193dddd-1000-7000-8000-"
	prefixAuthor     = "0193dddd-"
	idSindikasi      = "0193dddd-0000-7000-8000-000000000001"
	idUmpan          = "0193dddd-0000-7000-8000-000000000002"
	namaSindikasi    = "Kantor Berita Sindikasi"
)

var indexArtikel = []struct{ nama, ddl string }{
	{"idx_articles_created_at_id", `CREATE INDEX idx_articles_created_at_id ON articles (created_at DESC, id DESC)`},
	{"idx_articles_author_created", `CREATE INDEX idx_articles_author_created ON articles (author_id, created_at DESC, id DESC)`},
	{"idx_articles_search", `CREATE INDEX idx_articles_search ON articles USING GIN (search_vector)`},
}

type topik struct {
	nama        string
	awal, akhir float64
	permil      int
	ket         string
}

var daftarTopik = []topik{
	{"Liberio", 0.0005, 0.0007, 100, "baru, langka"},
	{"Utgard", 0.9000, 0.9002, 100, "lama, langka"},
	{"Shiganshina", 0.0000, 0.0020, 500, "baru, menengah"},
	{"Ragako", 0.6000, 0.6020, 500, "lama, menengah"},
	{"Marley", 0.3000, 0.5000, 200, "lama, umum"},
	{"Paradis", 0.0000, 1.0000, 30, "tersebar rata, umum"},
}

var (
	judulSubjekID = []string{"Warga", "Pemerintah", "Garnisun", "Pasukan Pengintai", "Operator", "Pedagang", "Petugas", "Relawan"}
	judulKerjaID  = []string{"laporkan", "tutup", "tambah", "periksa", "evaluasi", "batasi", "awasi", "umumkan"}
	judulObjekID  = []string{"akses tembok", "jadwal kereta", "pasokan gas", "rute logistik", "pos jaga", "distrik selatan", "gudang amunisi", "jalur evakuasi"}

	judulSubjekEN = []string{"Residents", "Officials", "The Garrison", "Survey Corps", "Operators", "Merchants", "Inspectors", "Volunteers"}
	judulKerjaEN  = []string{"report", "close", "expand", "inspect", "review", "restrict", "monitor", "announce"}
	judulObjekEN  = []string{"wall access", "train schedules", "gas supply", "logistics routes", "guard posts", "the southern district", "the armoury", "evacuation lanes"}

	kalimatAID = []string{
		"Laporan awal menyebutkan situasi di lapangan masih berubah cepat.",
		"Pihak berwenang meminta warga tetap tenang dan mengikuti arahan resmi.",
		"Belum ada keterangan tambahan dari pejabat yang berwenang pagi ini.",
		"Sejumlah saksi memberikan keterangan yang masih saling bertentangan.",
		"Proses verifikasi data lapangan dijadwalkan selesai pekan depan.",
		"Pengawasan diperketat di sejumlah titik yang dianggap rawan.",
		"Kegiatan sementara dialihkan ke lokasi cadangan yang lebih aman.",
		"Koordinasi antarunit dilakukan sejak dini hari tanpa jeda.",
		"Anggaran tambahan diusulkan untuk menutup kekurangan logistik.",
		"Evaluasi menyeluruh dilakukan setelah kondisi dinyatakan stabil.",
	}
	kalimatBID = []string{
		"Jalur utama ditutup sementara untuk kepentingan pemeriksaan.",
		"Pasokan dinyatakan cukup untuk kebutuhan dua pekan ke depan.",
		"Jadwal keberangkatan disesuaikan mengikuti kondisi cuaca terkini.",
		"Petugas tambahan dikerahkan ke distrik yang paling terdampak.",
		"Data korban masih dalam proses pencocokan dengan catatan resmi.",
		"Pos pemeriksaan baru mulai dioperasikan sejak akhir pekan lalu.",
		"Permintaan masyarakat meningkat sejak pengumuman pertama keluar.",
		"Peralatan manuver diperiksa ulang sebelum digunakan kembali.",
		"Rapat terbuka dijadwalkan di balai distrik pada pekan berikutnya.",
		"Keterangan resmi disampaikan setelah data terkumpul lengkap.",
	}
	kalimatCID = []string{
		"Warga diimbau tidak menyebarkan kabar yang belum terverifikasi.",
		"Operator menambah armada untuk mengantisipasi lonjakan penumpang.",
		"Tim teknis masih menelusuri penyebab gangguan yang terjadi.",
		"Perbaikan ditargetkan selesai sebelum musim hujan tiba.",
		"Laporan lengkap akan dipublikasikan melalui kanal resmi.",
		"Bantuan logistik mulai disalurkan ke titik pengungsian.",
		"Catatan perdagangan menunjukkan pergerakan yang bervariasi.",
		"Pemeriksaan rutin ditingkatkan frekuensinya bulan ini.",
		"Sejumlah ruas jalan belum dapat dilalui kendaraan besar.",
		"Pihak terkait menolak memberikan komentar untuk saat ini.",
	}

	kalimatAEN = []string{
		"Initial reports suggest the situation on the ground is still changing quickly.",
		"Authorities have asked residents to stay calm and follow official guidance.",
		"No further statement has been released by the responsible office today.",
		"Several witnesses have given accounts that still contradict one another.",
		"Verification of the field data is scheduled to conclude next week.",
		"Surveillance has been tightened at points considered vulnerable.",
		"Operations were temporarily moved to a safer backup location.",
		"Coordination between units has continued since the early hours.",
		"Additional budget has been proposed to cover the logistics shortfall.",
		"A full review will follow once conditions are declared stable.",
	}
	kalimatBEN = []string{
		"The main route was closed temporarily to allow for inspections.",
		"Supplies are reported sufficient to cover the next two weeks.",
		"Departure schedules were adjusted to follow the latest weather.",
		"Extra personnel have been deployed to the worst affected district.",
		"Casualty figures are still being matched against official records.",
		"A new checkpoint began operating over the previous weekend.",
		"Public demand has risen since the first announcement was issued.",
		"Manoeuvre gear is being re-inspected before it returns to service.",
		"An open meeting is scheduled at the district hall next week.",
		"An official statement will follow once the data is complete.",
	}
	kalimatCEN = []string{
		"Residents are urged not to circulate unverified information.",
		"Operators added vehicles to absorb the surge in passengers.",
		"Technical teams are still tracing the cause of the disruption.",
		"Repairs are targeted for completion before the rainy season.",
		"The full report will be published through official channels.",
		"Relief supplies have started reaching the shelter points.",
		"Trading records show movement that remains mixed.",
		"Routine inspections have been increased in frequency this month.",
		"Some stretches of road remain impassable for heavy vehicles.",
		"The parties involved declined to comment at this time.",
	}
)

const queryAuthorKhusus = `
INSERT INTO authors (id, name) VALUES ($1, $3), ($2, $3)
ON CONFLICT (id) DO NOTHING`

const queryAuthorTail = `
INSERT INTO authors (id, name)
SELECT
	'` + prefixAuthorTail + `' || lpad(i::text, 12, '0'),
	(ARRAY['Levi','Mikasa','Erwin','Hange','Armin','Eren','Jean','Sasha','Connie','Historia',
	       'Reiner','Annie','Bertholdt','Ymir','Krista','Marco','Petra','Oluo','Gunther','Eld',
	       'Nanaba','Mike','Rico','Ian','Mitabi','Dita','Keith','Dot','Nile','Zackly',
	       'Kenny','Traute','Hitch','Marlowe','Floch','Samuel','Daz','Hannah','Franz','Thomas'
	      ])[1 + (i % 40)]
	|| ' ' ||
	(ARRAY['Ackerman','Smith','Zoe','Arlert','Yeager','Kirstein','Braus','Springer','Reiss','Leonhart',
	       'Braun','Hoover','Fritz','Bott','Ral','Bozado','Schultz','Gelgar','Brzenska','Dietrich',
	       'Jarnach','Shadis','Pixis','Dok','Tybur','Grice','Carven','Fubar','Diamant','Lenz',
	       'Finger','Caven','Blouse','Berner','Forster','Wagner','Kruger','Magath','Azumabito','Nicolo'
	      ])[1 + ((i / 40) % 40)]
FROM generate_series(1, $1::bigint) AS s(i)
ON CONFLICT (id) DO NOTHING`

func sqlArray(xs []string) string {
	q := make([]string, len(xs))
	for i, x := range xs {
		q[i] = "'" + strings.ReplaceAll(x, "'", "''") + "'"
	}
	return "ARRAY[" + strings.Join(q, ", ") + "]::text[]"
}

func hash(seed int) string {
	return "(hashint8extended(i, " + strconv.Itoa(seed) + ") & 2147483647)"
}

func pilih(kolom string, n, seed int) string {
	return kolom + "[1 + " + hash(seed) + " % " + strconv.Itoa(n) + "]"
}

const (
	kondisiJudulEN = "i % 3 = 1"
	kondisiBodyEN  = "i % 3 >= 1"
)

func pilihBahasa(kondisi string, en, id []string) string {
	return "CASE WHEN " + kondisi + " THEN " + sqlArray(en) + " ELSE " + sqlArray(id) + " END"
}

func queryArtikel(maxParagraf int) string {
	minParagraf := (maxParagraf + 1) / 2
	pos := "((i - 1)::float8 / $4::float8)"

	var kasusTopik strings.Builder
	kasusTopik.WriteString("CASE")
	for j, t := range daftarTopik {
		fmt.Fprintf(&kasusTopik, "\n\t\t\tWHEN %s >= %s AND %s < %s AND %s %% 1000 < %d THEN '%s'",
			pos, strconv.FormatFloat(t.awal, 'f', -1, 64),
			pos, strconv.FormatFloat(t.akhir, 'f', -1, 64),
			hash(1000+j), t.permil, t.nama)
	}
	kasusTopik.WriteString("\n\t\tEND")

	paragraf := func(p int) string {
		return pilih("ka", len(kalimatAID), 100+p) + " || ' ' || " +
			pilih("kb", len(kalimatBID), 200+p) + " || ' ' || " +
			pilih("kc", len(kalimatCID), 300+p)
	}
	var body strings.Builder
	body.WriteString(paragraf(0))
	for p := 1; p < maxParagraf; p++ {
		if p < minParagraf {
			body.WriteString("\n\t\t|| E'\\n\\n' || " + paragraf(p))
		} else {
			fmt.Fprintf(&body, "\n\t\t|| CASE WHEN npar > %d THEN E'\\n\\n' || %s ELSE '' END", p, paragraf(p))
		}
	}

	npar := strconv.Itoa(minParagraf)
	if maxParagraf > minParagraf {
		npar += " + " + hash(1) + " % " + strconv.Itoa(maxParagraf-minParagraf+1)
	}

	return `
INSERT INTO articles (id, author_id, title, body, created_at, updated_at)
SELECT
	'` + prefixArtikel + `' || lpad(i::text, 12, '0'),
	CASE
		WHEN i % 10 < 3     THEN '` + idSindikasi + `'
		WHEN i % 100000 = 7 THEN '` + idUmpan + `'
		ELSE '` + prefixAuthorTail + `' || lpad((1 + (i * 7919) % $3::bigint)::text, 12, '0')
	END,
	CASE WHEN topik IS NULL THEN '' ELSE topik || ': ' END
		|| ` + pilih("js", len(judulSubjekID), 11) + `
		|| ' ' || ` + pilih("jk", len(judulKerjaID), 12) + `
		|| ' ' || ` + pilih("jo", len(judulObjekID), 13) + `,
	CASE
		WHEN topik IS NULL THEN ''
		WHEN enBody THEN 'Latest developments on ' || topik || ' are being closely monitored by officials. '
		ELSE 'Perkembangan terbaru terkait ' || topik || ' terus dipantau oleh petugas. '
	END
		|| ` + body.String() + `
		|| CASE WHEN enBody THEN ' Archive number ' ELSE ' Nomor arsip ' END || i || '.',
	ts,
	ts
FROM (
	SELECT
		i,
		` + kondisiBodyEN + ` AS enBody,
		` + npar + ` AS npar,
		` + kasusTopik.String() + ` AS topik,
		` + pilihBahasa(kondisiJudulEN, judulSubjekEN, judulSubjekID) + ` AS js,
		` + pilihBahasa(kondisiJudulEN, judulKerjaEN, judulKerjaID) + ` AS jk,
		` + pilihBahasa(kondisiJudulEN, judulObjekEN, judulObjekID) + ` AS jo,
		` + pilihBahasa(kondisiBodyEN, kalimatAEN, kalimatAID) + ` AS ka,
		` + pilihBahasa(kondisiBodyEN, kalimatBEN, kalimatBID) + ` AS kb,
		` + pilihBahasa(kondisiBodyEN, kalimatCEN, kalimatCID) + ` AS kc,
		'` + waktuTerbaru + `'::timestamptz
			- (` + pos + ` * ` + strconv.Itoa(rentangDetik) + `) * interval '1 second' AS ts
	FROM generate_series($1::bigint, $2::bigint) AS s(i)
	OFFSET 0
) x
ON CONFLICT (id) DO NOTHING`
}

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		log.Fatalf("bench gagal : %v", err)
	}
}

type opsi struct {
	jumlah   int64
	workers  int
	paragraf int
}

func run() error {
	cmd := "up"
	args := os.Args[1:]
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	if cmd != "up" && cmd != "down" {
		return fmt.Errorf("command bench %q tidak valid, pilihannya: up, down", cmd)
	}

	fs := flag.NewFlagSet("bench "+cmd, flag.ContinueOnError)
	workers := fs.Int("workers", defaultWorkers, "jumlah koneksi insert paralel")
	paragraf := fs.Int("paragraf", defaultParagraf, "paragraf maksimum per body, tiap paragraf 3 kalimat (minimumnya separuh)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "pakai: go run ./cmd/bench up [-workers N] [-paragraf N] [jumlah]")
		fmt.Fprintln(os.Stderr, "       go run ./cmd/bench down")
		fs.PrintDefaults()
	}

	var posisi []string
	for {
		if err := fs.Parse(args); err != nil {
			return err
		}
		if fs.NArg() == 0 {
			break
		}
		posisi = append(posisi, fs.Arg(0))
		args = fs.Args()[1:]
	}

	o := opsi{jumlah: defaultJumlah, workers: *workers, paragraf: *paragraf}
	if cmd == "up" && len(posisi) > 0 {
		n, err := strconv.ParseInt(posisi[0], 10, 64)
		if err != nil || n < 1 {
			return fmt.Errorf("jumlah baris %q tidak valid, harus bilangan bulat positif", posisi[0])
		}
		o.jumlah = n
	}
	if len(posisi) > 1 {
		return fmt.Errorf("argumen berlebih: %v", posisi[1:])
	}
	if o.workers < 1 || o.workers > 64 {
		return fmt.Errorf("-workers harus 1-64")
	}
	if o.paragraf < 1 || o.paragraf > 30 {
		return fmt.Errorf("-paragraf harus 1-30")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if m := cfg.DB.MaxOpenConns; m > 0 && o.workers > m {
		fmt.Printf("workers dibatasi ke %d mengikuti DB_MAX_OPEN_CONNS\n", m)
		o.workers = m
	}

	ctx := context.Background()
	db, err := database.NewPostgres(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer db.Close()

	if cmd == "down" {
		return turun(ctx, db)
	}
	return naik(ctx, db, o)
}

func sesi(ctx context.Context, db *sql.DB, paralelMaintenance int) (*sql.Conn, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("pinjam koneksi: %w", err)
	}
	for _, s := range []string{
		`SET statement_timeout = 0`,
		`SET maintenance_work_mem = '1GB'`,
		`SET synchronous_commit = off`,
		`SET max_parallel_maintenance_workers = ` + strconv.Itoa(paralelMaintenance),
	} {
		if _, err := conn.ExecContext(ctx, s); err != nil {
			conn.Close()
			return nil, fmt.Errorf("%s: %w", s, err)
		}
	}
	return conn, nil
}

func umur(pos float64) string {
	hari := pos * rentangDetik / 86400
	if hari < 2 {
		return fmt.Sprintf("%.0f jam", hari*24)
	}
	return fmt.Sprintf("%.0f hari", hari)
}

func naik(ctx context.Context, db *sql.DB, o opsi) error {
	jumlahAuthor := o.jumlah*7/10/70 + 1
	hariRentang := rentangDetik / 86400

	fmt.Printf("artikel       : %d\n", o.jumlah)
	fmt.Printf("workers       : %d\n", o.workers)
	minPar := (o.paragraf + 1) / 2
	fmt.Printf("paragraf body : %d-%d (3 kalimat per paragraf)\n", minPar, o.paragraf)

	rataPar := float64(minPar+o.paragraf) / 2
	fmt.Printf("perkiraan     : ~%.1f GB di disk (kasar)\n", float64(o.jumlah)*(1000+600*rataPar)/1e9)
	fmt.Printf("author ekor   : %d\n", jumlahAuthor)
	fmt.Printf("sindikasi     : ~%d artikel (30%%)\n", o.jumlah*3/10)
	fmt.Printf("rentang waktu : %d hari (~%d artikel/hari)\n\n", hariRentang, o.jumlah/int64(hariRentang))

	mulai := time.Now()

	conn, err := sesi(ctx, db, min(o.workers, 8))
	if err != nil {
		return err
	}
	fmt.Println("drop index artikel...")
	for _, idx := range indexArtikel {
		if _, err := conn.ExecContext(ctx, `DROP INDEX IF EXISTS `+idx.nama); err != nil {
			conn.Close()
			return fmt.Errorf("drop %s: %w", idx.nama, err)
		}
	}
	fmt.Println("insert authors...")
	if _, err := conn.ExecContext(ctx, queryAuthorKhusus, idSindikasi, idUmpan, namaSindikasi); err != nil {
		conn.Close()
		return fmt.Errorf("insert author khusus: %w", err)
	}
	if _, err := conn.ExecContext(ctx, queryAuthorTail, jumlahAuthor); err != nil {
		conn.Close()
		return fmt.Errorf("insert author ekor: %w", err)
	}
	conn.Close()

	fmt.Printf("insert %d artikel, batch %d, %d worker...\n", o.jumlah, ukuranBatch, o.workers)
	tInsert := time.Now()
	if err := insertParalel(ctx, db, queryArtikel(o.paragraf), o, jumlahAuthor); err != nil {
		return err
	}
	fmt.Printf("insert selesai dalam %s\n\n", time.Since(tInsert).Round(time.Second))

	conn, err = sesi(ctx, db, min(o.workers, 8))
	if err != nil {
		return err
	}
	defer conn.Close()

	fmt.Println("bangun ulang index (GIN terakhir, dan paling lama)...")
	for _, idx := range indexArtikel {
		t := time.Now()
		if _, err := conn.ExecContext(ctx, idx.ddl); err != nil {
			return fmt.Errorf("create %s: %w", idx.nama, err)
		}
		fmt.Printf("  %s  %s\n", idx.nama, time.Since(t).Round(time.Second))
	}

	fmt.Println()
	fmt.Println("ANALYZE...")
	if err := analyze(ctx, conn); err != nil {
		return err
	}

	fmt.Printf("\nselesai, total %s\n\n", time.Since(mulai).Round(time.Second))

	fmt.Println("kata kunci uji search (perkiraan jumlah artikel):")
	for _, t := range daftarTopik {
		perkiraan := float64(o.jumlah) * (t.akhir - t.awal) * float64(t.permil) / 1000
		fmt.Printf("  %-12s %-20s ~%-9.0f umur %s - %s\n", t.nama, t.ket, perkiraan, umur(t.awal), umur(t.akhir))
	}
	fmt.Println("  arsip N      tepat 1 artikel      (\"Nomor arsip 123\" / \"Archive number 123\")")
	fmt.Println()
	fmt.Println("author uji:")
	fmt.Printf("  besar : %s (~%d artikel)\n", idSindikasi, o.jumlah*3/10)
	fmt.Printf("  kecil : %s (~%d artikel)\n", idUmpan, o.jumlah/100000)
	fmt.Println()
	fmt.Println("ukuran nyata: SELECT pg_size_pretty(pg_total_relation_size('articles')), count(*) FROM articles;")
	return nil
}

func insertParalel(ctx context.Context, db *sql.DB, query string, o opsi, jumlahAuthor int64) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type batch struct{ awal, akhir int64 }
	jobs := make(chan batch)
	go func() {
		defer close(jobs)
		for awal := int64(1); awal <= o.jumlah; awal += ukuranBatch {
			select {
			case jobs <- batch{awal, min(awal+ukuranBatch-1, o.jumlah)}:
			case <-ctx.Done():
				return
			}
		}
	}()

	var (
		wg         sync.WaitGroup
		once       sync.Once
		errPertama error
		mu         sync.Mutex
		selesai    int64
	)
	gagal := func(err error) {
		once.Do(func() {
			errPertama = err
			cancel()
		})
	}
	mulai := time.Now()

	for w := 0; w < o.workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn, err := sesi(ctx, db, 0)
			if err != nil {
				gagal(err)
				return
			}
			defer conn.Close()

			for b := range jobs {
				t := time.Now()
				if _, err := conn.ExecContext(ctx, query, b.awal, b.akhir, jumlahAuthor, o.jumlah); err != nil {
					gagal(fmt.Errorf("insert artikel %d-%d: %w", b.awal, b.akhir, err))
					return
				}

				mu.Lock()
				selesai += b.akhir - b.awal + 1
				laju := float64(selesai) / time.Since(mulai).Seconds()
				sisa := time.Duration(float64(o.jumlah-selesai)/laju) * time.Second
				fmt.Printf("  %d/%d  %.0f baris/detik  batch %d-%d %s  sisa ~%s\n",
					selesai, o.jumlah, laju, b.awal, b.akhir,
					time.Since(t).Round(time.Millisecond), sisa.Round(time.Second))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return errPertama
}

func turun(ctx context.Context, db *sql.DB) error {
	conn, err := sesi(ctx, db, 0)
	if err != nil {
		return err
	}
	defer conn.Close()

	fmt.Println("DELETE data bench. Di puluhan juta baris ini lambat dan nulis WAL besar —")
	fmt.Println("untuk skala besar pakai database terpisah lalu DROP DATABASE.")
	fmt.Println()

	mulai := time.Now()
	for _, s := range []struct{ label, query string }{
		{"articles", `DELETE FROM articles WHERE id LIKE '` + prefixArtikel + `%'`},
		{"authors", `DELETE FROM authors WHERE id LIKE '` + prefixAuthor + `%'`},
	} {
		t := time.Now()
		res, err := conn.ExecContext(ctx, s.query)
		if err != nil {
			return fmt.Errorf("hapus %s: %w", s.label, err)
		}
		n, _ := res.RowsAffected()
		fmt.Printf("  %s: %d baris dihapus  %s\n", s.label, n, time.Since(t).Round(time.Second))
	}

	if err := analyze(ctx, conn); err != nil {
		return err
	}
	fmt.Printf("selesai dalam %s\n", time.Since(mulai).Round(time.Second))
	return nil
}

func analyze(ctx context.Context, conn *sql.Conn) error {
	for _, t := range []string{"articles", "authors"} {
		if _, err := conn.ExecContext(ctx, `ANALYZE `+t); err != nil {
			return fmt.Errorf("analyze %s: %w", t, err)
		}
	}
	return nil
}
