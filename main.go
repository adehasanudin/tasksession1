package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Category merepresentasikan data kategori yang disimpan di API.
type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// CategoryStore menyimpan kategori di memori dan menjaga akses konkuren.
type CategoryStore struct {
	mu     sync.RWMutex
	data   map[int]Category
	nextID int
}

// newCategoryStore membuat store baru beserta data contoh.
func newCategoryStore() *CategoryStore {
	// Inisialisasi map penyimpanan dan ID awal.
	store := &CategoryStore{
		data:   make(map[int]Category),
		nextID: 1,
	}

	// Data contoh awal agar API langsung berisi isi.
	seed := []Category{
		{Name: "Peralatan Dapur", Description: "Kebutuhan memasak harian seperti panci, wajan, dan alat masak."},
		{Name: "Elektronik", Description: "Perangkat elektronik rumah tangga dan aksesori pendukung."},
		{Name: "Pakaian Pria", Description: "Koleksi pakaian kasual dan formal untuk pria."},
		{Name: "Pakaian Wanita", Description: "Aneka pakaian untuk kegiatan sehari-hari dan acara khusus."},
		{Name: "Buku dan Alat Tulis", Description: "Buku bacaan, alat tulis, dan perlengkapan belajar."},
		{Name: "Kebutuhan Bayi", Description: "Perlengkapan bayi mulai dari pakaian hingga perawatan."},
		{Name: "Olahraga", Description: "Peralatan olahraga dan kebutuhan latihan."},
		{Name: "Kesehatan", Description: "Produk kesehatan, vitamin, dan alat cek sederhana."},
		{Name: "Makanan Ringan", Description: "Camilan gurih dan manis untuk menemani waktu santai."},
		{Name: "Hobi dan Koleksi", Description: "Barang hobi, koleksi, dan perlengkapan kreatif."},
		{Name: "Perawatan Kulit", Description: "Produk skincare harian untuk menjaga kesehatan kulit."},
		{Name: "Perabot Rumah", Description: "Furnitur dan perlengkapan rumah tangga."},
		{Name: "Alat Musik", Description: "Instrumen musik dan aksesori pendukung."},
		{Name: "Perlengkapan Outdoor", Description: "Peralatan camping dan aktivitas luar ruangan."},
		{Name: "Kendaraan dan Aksesori", Description: "Aksesori kendaraan untuk kenyamanan berkendara."},
	}

	// Simpan data contoh ke store agar punya ID otomatis.
	for _, c := range seed {
		store.Create(c)
	}

	return store
}

// List mengembalikan semua kategori dengan urutan ID naik.
func (s *CategoryStore) List() []Category {
	// Kunci baca agar aman saat akses data bersamaan.
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Ubah map ke slice agar bisa diurutkan.
	items := make([]Category, 0, len(s.data))
	for _, c := range s.data {
		items = append(items, c)
	}

	// Urutkan berdasarkan ID agar konsisten.
	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})

	return items
}

// Get mencari satu kategori berdasarkan ID.
func (s *CategoryStore) Get(id int) (Category, bool) {
	// Kunci baca untuk mengambil satu data.
	s.mu.RLock()
	defer s.mu.RUnlock()

	c, ok := s.data[id]
	return c, ok
}

// Create menambahkan kategori baru dan menghasilkan ID otomatis.
func (s *CategoryStore) Create(c Category) Category {
	// Kunci tulis karena ada perubahan data.
	s.mu.Lock()
	defer s.mu.Unlock()

	// Set ID baru dan simpan ke map.
	c.ID = s.nextID
	s.nextID++
	s.data[c.ID] = c
	return c
}

// Update memperbarui data kategori berdasarkan ID.
func (s *CategoryStore) Update(id int, c Category) (Category, bool) {
	// Kunci tulis untuk mengubah data.
	s.mu.Lock()
	defer s.mu.Unlock()

	// Cek apakah ID ada.
	current, ok := s.data[id]
	if !ok {
		return Category{}, false
	}

	// Perbarui field yang diizinkan.
	current.Name = c.Name
	current.Description = c.Description
	s.data[id] = current
	return current, true
}

// Delete menghapus kategori berdasarkan ID.
func (s *CategoryStore) Delete(id int) bool {
	// Kunci tulis untuk menghapus data.
	s.mu.Lock()
	defer s.mu.Unlock()

	// Pastikan ID ada sebelum delete.
	if _, ok := s.data[id]; !ok {
		return false
	}
	delete(s.data, id)
	return true
}

// categoryInput adalah struktur input untuk create/update.
type categoryInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// main menyiapkan store, routing, dan menjalankan server HTTP.
func main() {
	// Siapkan store dengan data awal.
	store := newCategoryStore()

	// Konfigurasi router dan handler.
	mux := http.NewServeMux()
	mux.HandleFunc("/", indexHandler())
	mux.HandleFunc("/health", healthHandler())
	mux.HandleFunc("/api/categories", categoriesHandler(store))
	mux.HandleFunc("/api/categories/", categoryHandler(store))

	// Jalankan server HTTP.
	log.Println("API berjalan di http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

// indexHandler menyajikan halaman utama untuk mencoba endpoint API.
func indexHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Batasi hanya GET untuk halaman utama.
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeError(w, http.StatusMethodNotAllowed, "method tidak diizinkan")
			return
		}

		// Pastikan hanya path "/" yang menerima HTML.
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		// Kirim HTML statis sebagai halaman utama.
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(indexHTML))
	}
}

// healthHandler menangani endpoint GET /health.
func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Hanya izinkan GET untuk health check.
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeError(w, http.StatusMethodNotAllowed, "method tidak diizinkan")
			return
		}

		// Balas status API dalam format JSON.
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "OK",
			"message": "API Running",
		})
	}
}

// categoriesHandler menangani endpoint /api/categories untuk list dan create.
func categoriesHandler(store *CategoryStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Pilih logika berdasarkan method HTTP.
		switch r.Method {
		case http.MethodGet:
			// Ambil semua kategori.
			items := store.List()
			writeJSON(w, http.StatusOK, items)
		case http.MethodPost:
			// Baca payload JSON.
			var input categoryInput
			dec := json.NewDecoder(r.Body)
			// Tolak field yang tidak dikenal untuk menjaga input bersih.
			dec.DisallowUnknownFields()
			if err := dec.Decode(&input); err != nil {
				writeError(w, http.StatusBadRequest, "payload tidak valid")
				return
			}

			// Rapikan input agar tidak ada spasi berlebih.
			input.Name = strings.TrimSpace(input.Name)
			input.Description = strings.TrimSpace(input.Description)
			// Validasi wajib isi.
			if input.Name == "" || input.Description == "" {
				writeError(w, http.StatusBadRequest, "name dan description wajib diisi")
				return
			}

			// Simpan data baru ke store.
			created := store.Create(Category{
				Name:        input.Name,
				Description: input.Description,
			})
			writeJSON(w, http.StatusCreated, created)
		default:
			w.Header().Set("Allow", "GET, POST")
			writeError(w, http.StatusMethodNotAllowed, "method tidak diizinkan")
		}
	}
}

// categoryHandler menangani endpoint /api/categories/{id} untuk detail, update, dan delete.
func categoryHandler(store *CategoryStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Terima /api/categories/ sebagai alias dari /api/categories.
		if r.URL.Path == "/api/categories/" {
			categoriesHandler(store)(w, r)
			return
		}

		// Ambil ID dari URL.
		id, ok := parseCategoryID(r.URL.Path)
		if !ok {
			writeError(w, http.StatusNotFound, "endpoint tidak ditemukan")
			return
		}

		// Pilih logika berdasarkan method HTTP.
		switch r.Method {
		case http.MethodGet:
			// Ambil detail kategori.
			item, found := store.Get(id)
			if !found {
				writeError(w, http.StatusNotFound, "kategori tidak ditemukan")
				return
			}
			writeJSON(w, http.StatusOK, item)
		case http.MethodPut:
			// Baca payload JSON untuk update.
			var input categoryInput
			dec := json.NewDecoder(r.Body)
			// Tolak field yang tidak dikenal.
			dec.DisallowUnknownFields()
			if err := dec.Decode(&input); err != nil {
				writeError(w, http.StatusBadRequest, "payload tidak valid")
				return
			}

			// Rapikan input.
			input.Name = strings.TrimSpace(input.Name)
			input.Description = strings.TrimSpace(input.Description)
			// Validasi wajib isi.
			if input.Name == "" || input.Description == "" {
				writeError(w, http.StatusBadRequest, "name dan description wajib diisi")
				return
			}

			// Update data jika ID ditemukan.
			updated, found := store.Update(id, Category{
				Name:        input.Name,
				Description: input.Description,
			})
			if !found {
				writeError(w, http.StatusNotFound, "kategori tidak ditemukan")
				return
			}
			writeJSON(w, http.StatusOK, updated)
		case http.MethodDelete:
			// Hapus data berdasarkan ID.
			if !store.Delete(id) {
				writeError(w, http.StatusNotFound, "kategori tidak ditemukan")
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{
				"message": "sukses delete",
			})
		default:
			w.Header().Set("Allow", "GET, PUT, DELETE")
			writeError(w, http.StatusMethodNotAllowed, "method tidak diizinkan")
		}
	}
}

// parseCategoryID mengambil ID dari path /api/categories/{id}.
func parseCategoryID(path string) (int, bool) {
	const prefix = "/api/categories/"
	// Path harus diawali prefix yang benar.
	if !strings.HasPrefix(path, prefix) {
		return 0, false
	}
	// Ambil bagian ID setelah prefix.
	idPart := strings.TrimPrefix(path, prefix)
	// Tolak jika kosong atau ada segmen tambahan.
	if idPart == "" || strings.Contains(idPart, "/") {
		return 0, false
	}
	// Konversi string ID ke integer.
	id, err := strconv.Atoi(idPart)
	if err != nil {
		return 0, false
	}
	return id, true
}

// writeJSON menulis response JSON dengan status tertentu.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	// Set tipe konten agar client tahu formatnya.
	w.Header().Set("Content-Type", "application/json")
	// Tulis status terlebih dahulu.
	w.WriteHeader(status)
	// Encode JSON dengan indent agar mudah dibaca.
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
}

// writeError menulis response error dalam format JSON.
func writeError(w http.ResponseWriter, status int, message string) {
	// Bungkus pesan error supaya konsisten.
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

const indexHTML = `<!doctype html>
<html lang="id">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>API Kategori - Playground</title>
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Newsreader:wght@400;600&family=Space+Grotesk:wght@400;500;600;700&display=swap" rel="stylesheet">
  <style>
    :root {
      --bg: #f4f1ec;
      --bg-2: #e7eef5;
      --ink: #1d252c;
      --muted: #5a6672;
      --accent: #ff6b35;
      --accent-2: #2ec4b6;
      --card: rgba(255, 255, 255, 0.9);
      --border: rgba(17, 24, 39, 0.12);
      --shadow: 0 20px 40px rgba(20, 32, 44, 0.12);
    }

    * {
      box-sizing: border-box;
    }

    body {
      margin: 0;
      font-family: "Space Grotesk", sans-serif;
      color: var(--ink);
      background: radial-gradient(1200px 600px at 20% -10%, #fff7ea 0%, transparent 60%),
        radial-gradient(800px 400px at 90% 10%, #e9fbf8 0%, transparent 60%),
        linear-gradient(180deg, var(--bg) 0%, var(--bg-2) 100%);
      min-height: 100vh;
    }

    body::before {
      content: "";
      position: fixed;
      inset: 0;
      background: radial-gradient(300px 300px at 15% 40%, rgba(255, 107, 53, 0.12), transparent 65%),
        radial-gradient(260px 260px at 80% 70%, rgba(46, 196, 182, 0.12), transparent 60%);
      pointer-events: none;
      z-index: -1;
    }

    .shell {
      max-width: 1100px;
      margin: 0 auto;
      padding: 48px 20px 80px;
      display: grid;
      gap: 28px;
    }

    .hero {
      display: grid;
      gap: 14px;
      padding: 32px;
      border-radius: 20px;
      background: var(--card);
      box-shadow: var(--shadow);
      animation: rise 0.6s ease;
    }

    h1 {
      margin: 0;
      font-family: "Newsreader", serif;
      font-weight: 600;
      font-size: clamp(2rem, 3vw, 2.8rem);
    }

    .hero p {
      margin: 0;
      color: var(--muted);
      max-width: 700px;
      line-height: 1.6;
    }

    .tag {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      background: rgba(255, 107, 53, 0.12);
      color: #a6421c;
      border-radius: 999px;
      padding: 6px 12px;
      font-weight: 600;
      font-size: 0.85rem;
      letter-spacing: 0.02em;
      width: fit-content;
    }

    .grid {
      display: grid;
      gap: 20px;
      grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
    }

    .card {
      background: var(--card);
      border-radius: 18px;
      border: 1px solid var(--border);
      padding: 24px;
      box-shadow: var(--shadow);
      animation: rise 0.6s ease;
    }

    .card h2 {
      margin: 0 0 12px;
      font-size: 1.2rem;
    }

    .endpoint-list {
      list-style: none;
      padding: 0;
      margin: 0;
      display: grid;
      gap: 10px;
    }

    .endpoint-list li {
      display: grid;
      gap: 4px;
      padding: 10px 12px;
      border-radius: 12px;
      background: rgba(46, 196, 182, 0.08);
      font-size: 0.95rem;
    }

    .endpoint-list code {
      font-family: "Space Grotesk", sans-serif;
      font-weight: 600;
      color: #0f3b3a;
    }

    .tester {
      display: grid;
      gap: 20px;
      grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
    }

    label {
      display: block;
      font-weight: 600;
      font-size: 0.9rem;
      margin-bottom: 6px;
    }

    input, textarea {
      width: 100%;
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 10px 12px;
      font-size: 0.95rem;
      font-family: "Space Grotesk", sans-serif;
      background: #fff;
    }

    textarea {
      min-height: 90px;
      resize: vertical;
    }

    button {
      border: none;
      border-radius: 12px;
      padding: 10px 14px;
      font-weight: 600;
      font-size: 0.95rem;
      color: #fff;
      background: linear-gradient(120deg, var(--accent), #ff9d6c);
      cursor: pointer;
      transition: transform 0.2s ease, box-shadow 0.2s ease;
      box-shadow: 0 10px 20px rgba(255, 107, 53, 0.25);
    }

    button.alt {
      background: linear-gradient(120deg, var(--accent-2), #6de7dc);
      box-shadow: 0 10px 20px rgba(46, 196, 182, 0.2);
    }

    button:hover {
      transform: translateY(-2px);
      box-shadow: 0 14px 26px rgba(0, 0, 0, 0.15);
    }

    .stack {
      display: grid;
      gap: 12px;
    }

    .row {
      display: grid;
      gap: 12px;
    }

    .row-2 {
      grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
    }

    .output {
      display: grid;
      gap: 12px;
    }

    .status {
      display: inline-flex;
      gap: 8px;
      align-items: center;
      padding: 8px 12px;
      border-radius: 999px;
      background: rgba(15, 59, 58, 0.1);
      font-weight: 600;
      font-size: 0.9rem;
      color: #0f3b3a;
      width: fit-content;
    }

    .full-link {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      color: #0f3b3a;
      font-weight: 600;
      text-decoration: none;
      border-bottom: 1px dashed rgba(15, 59, 58, 0.4);
      width: fit-content;
    }

    .full-link:hover {
      color: #0b2322;
      border-bottom-color: rgba(15, 59, 58, 0.7);
    }

    pre {
      margin: 0;
      padding: 16px;
      border-radius: 14px;
      background: #0f1720;
      color: #e2e8f0;
      font-size: 0.85rem;
      overflow: auto;
    }

    @keyframes rise {
      from {
        opacity: 0;
        transform: translateY(10px);
      }
      to {
        opacity: 1;
        transform: translateY(0);
      }
    }
  </style>
</head>
<body>
  <div class="shell">
    <header class="hero">
      <span class="tag">API made with GO</span>
      <h1>Task Session 1</h1>
      <p>Halaman ini menampilkan daftar endpoint dan kamu bisa test semua operasi CRUD langsung dari browser.</p>
    </header>

    <section class="grid">
      <div class="card">
        <h2>Daftar Endpoint</h2>
        <ul class="endpoint-list">
          <li><code>GET /health</code><span>Cek status server</span></li>
          <li><code>GET /api/categories</code><span>Ambil semua kategori</span></li>
          <li><code>POST /api/categories</code><span>Tambah kategori</span></li>
          <li><code>GET /api/categories/{id}</code><span>Detail kategori</span></li>
          <li><code>PUT /api/categories/{id}</code><span>Update kategori</span></li>
          <li><code>DELETE /api/categories/{id}</code><span>Hapus kategori</span></li>
        </ul>
      </div>
      <div class="card stack">
        <h2>Server Target</h2>
        <div>
          <label for="baseUrl">Base URL</label>
          <input id="baseUrl" type="text" value="">
        </div>
        <div class="row row-2">
          <button id="btnHealth" class="alt" type="button">GET /health</button>
          <button id="btnGetAll" type="button">GET /api/categories</button>
        </div>
        <p style="margin:0;color:var(--muted);font-size:0.9rem;">Jika kamu menjalankan server di port lain, cukup ubah Base URL.</p>
      </div>
    </section>

    <section class="tester">
      <div class="card stack">
        <h2>GET by ID</h2>
        <div class="row">
          <div>
            <label for="getId">ID Kategori</label>
            <input id="getId" type="number" min="1" placeholder="contoh: 1">
          </div>
          <button id="btnGetById" class="alt" type="button">GET /api/categories/{id}</button>
        </div>
      </div>

      <div class="card stack">
        <h2>POST (Tambah)</h2>
        <div>
          <label for="postName">Nama</label>
          <input id="postName" type="text" placeholder="contoh: Peralatan Kantor">
        </div>
        <div>
          <label for="postDesc">Deskripsi</label>
          <textarea id="postDesc" placeholder="contoh: Alat tulis dan kebutuhan kerja harian."></textarea>
        </div>
        <button id="btnPost" type="button">POST /api/categories</button>
      </div>

      <div class="card stack">
        <h2>PUT (Update)</h2>
        <div>
          <label for="putId">ID Kategori</label>
          <input id="putId" type="number" min="1" placeholder="contoh: 1">
        </div>
        <div>
          <label for="putName">Nama</label>
          <input id="putName" type="text" placeholder="contoh: Elektronik Rumah">
        </div>
        <div>
          <label for="putDesc">Deskripsi</label>
          <textarea id="putDesc" placeholder="contoh: Perangkat elektronik untuk rumah tangga."></textarea>
        </div>
        <button id="btnPut" class="alt" type="button">PUT /api/categories/{id}</button>
      </div>

      <div class="card stack">
        <h2>DELETE</h2>
        <div>
          <label for="deleteId">ID Kategori</label>
          <input id="deleteId" type="number" min="1" placeholder="contoh: 1">
        </div>
        <button id="btnDelete" type="button">DELETE /api/categories/{id}</button>
      </div>
    </section>

    <section id="response" class="card output">
      <h2>Response</h2>
      <span id="resultStatus" class="status">Belum ada request</span>
      <a id="resultLink" class="full-link" href="#" target="_blank" rel="noopener">Link: -</a>
      <pre id="resultBody">{}</pre>
    </section>
  </div>

  <script>
    const baseUrlInput = document.getElementById("baseUrl");
    const resultStatus = document.getElementById("resultStatus");
    const resultLink = document.getElementById("resultLink");
    const resultBody = document.getElementById("resultBody");

    function normalizeBaseUrl() {
      const raw = baseUrlInput.value.trim();
      const value = raw || window.location.origin;
      return value.replace(/\/+$/, "");
    }

    window.addEventListener("load", () => {
      if (!baseUrlInput.value.trim()) {
        baseUrlInput.value = window.location.origin;
      }
    });

    function showResult(method, path, status, body, duration) {
      resultStatus.textContent = method + " " + path + " -> " + status + " (" + duration + "ms)";
      const fullUrl = normalizeBaseUrl() + path;
      resultLink.textContent = "Link: " + fullUrl;
      resultLink.href = fullUrl;
      if (body === "" || body === null || body === undefined) {
        resultBody.textContent = "";
        return;
      }
      if (typeof body === "string") {
        resultBody.textContent = body;
        return;
      }
      resultBody.textContent = JSON.stringify(body, null, 2);
    }

    function scrollToResponse() {
      document.getElementById("response").scrollIntoView({ behavior: "smooth", block: "start" });
    }

    async function sendRequest(method, path, payload) {
      const url = normalizeBaseUrl() + path;
      const options = { method, headers: {} };
      if (payload) {
        options.headers["Content-Type"] = "application/json";
        options.body = JSON.stringify(payload);
      }
      const start = performance.now();
      try {
        const res = await fetch(url, options);
        const text = await res.text();
        let data = null;
        if (text) {
          try {
            data = JSON.parse(text);
          } catch (err) {
            data = text;
          }
        }
        const duration = Math.round(performance.now() - start);
        showResult(method, path, res.status, data, duration);
      } catch (err) {
        const duration = Math.round(performance.now() - start);
        showResult(method, path, "ERROR", { error: String(err) }, duration);
      }
    }

    function getNumberValue(id) {
      const raw = document.getElementById(id).value.trim();
      if (!raw) {
        return null;
      }
      return Number(raw);
    }

    document.getElementById("btnHealth").addEventListener("click", () => {
      scrollToResponse();
      sendRequest("GET", "/health");
    });

    document.getElementById("btnGetAll").addEventListener("click", () => {
      scrollToResponse();
      sendRequest("GET", "/api/categories");
    });

    document.getElementById("btnGetById").addEventListener("click", () => {
      scrollToResponse();
      const id = getNumberValue("getId");
      if (!id) {
        showResult("GET", "/api/categories/{id}", "ERROR", { error: "ID wajib diisi" }, 0);
        return;
      }
      sendRequest("GET", "/api/categories/" + id);
    });

    document.getElementById("btnPost").addEventListener("click", () => {
      scrollToResponse();
      const name = document.getElementById("postName").value.trim();
      const description = document.getElementById("postDesc").value.trim();
      if (!name || !description) {
        showResult("POST", "/api/categories", "ERROR", { error: "Nama dan deskripsi wajib diisi" }, 0);
        return;
      }
      sendRequest("POST", "/api/categories", { name, description });
    });

    document.getElementById("btnPut").addEventListener("click", () => {
      scrollToResponse();
      const id = getNumberValue("putId");
      const name = document.getElementById("putName").value.trim();
      const description = document.getElementById("putDesc").value.trim();
      if (!id || !name || !description) {
        showResult("PUT", "/api/categories/{id}", "ERROR", { error: "ID, nama, dan deskripsi wajib diisi" }, 0);
        return;
      }
      sendRequest("PUT", "/api/categories/" + id, { name, description });
    });

    document.getElementById("btnDelete").addEventListener("click", () => {
      scrollToResponse();
      const id = getNumberValue("deleteId");
      if (!id) {
        showResult("DELETE", "/api/categories/{id}", "ERROR", { error: "ID wajib diisi" }, 0);
        return;
      }
      sendRequest("DELETE", "/api/categories/" + id);
    });
  </script>
</body>
</html>`
