# 🤖 AI Model App

![Go](https://img.shields.io/badge/Go-1.21.5-00ADD8?style=flat&logo=go)
![Gin](https://img.shields.io/badge/Gin-v1.10.0-00ADD8?style=flat&logo=go)
![HuggingFace](https://img.shields.io/badge/HuggingFace-API-FFD21E?style=flat&logo=huggingface)
![License](https://img.shields.io/badge/License-MIT-green.svg)

Aplikasi web berbasis Go yang mengintegrasikan berbagai model AI dari Hugging Face untuk melakukan translation, chat/question-answering, dan text processing. Dibangun dengan framework Gin dan menggunakan Hugging Face Inference API.

**Proyek ini dibuat untuk SIKM Batch 6 House BE7 - 2024**

---

## 📋 Daftar Isi

- [Fitur](#-fitur)
- [Tech Stack](#-tech-stack)
- [Struktur Proyek](#-struktur-proyek)
- [Prerequisites](#-prerequisites)
- [Instalasi](#-instalasi)
- [Konfigurasi](#-konfigurasi)
- [Cara Menjalankan](#-cara-menjalankan)
- [API Endpoints](#-api-endpoints)
- [Model AI yang Digunakan](#-model-ai-yang-digunakan)
- [Penggunaan](#-penggunaan)
- [Testing](#-testing)
- [Developer](#-developer)
- [License](#-license)

---

## ✨ Fitur

### 1. **Translation (Indonesian → English)**
- Menerjemahkan teks dari Bahasa Indonesia ke Bahasa Inggris
- Menggunakan model `Helsinki-NLP/opus-mt-id-en`
- Interface web yang user-friendly

### 2. **AI Chat / Question Answering**
- Chat interaktif dengan AI
- Mendukung pertanyaan dalam berbagai topik
- Respons dalam Bahasa Indonesia
- Fallback system dengan multiple models untuk keandalan tinggi
- Model utama: `Qwen/Qwen2.5-7B-Instruct`
- Model fallback: `google/flan-t5-base`, `HuggingFaceH4/zephyr-7b-beta`, `tiiuae/falcon-7b-instruct`

### 3. **Mask Model (BERT)**
- Fill-in-the-blank menggunakan model BERT
- Endpoint API untuk integrasi dengan aplikasi lain
- Menggunakan model `bert-base-uncased`

---

## 🛠 Tech Stack

### Backend
- **Go 1.21.5** - Programming language
- **Gin Web Framework** - HTTP web framework
- **godotenv** - Environment variable management

### Frontend
- **HTML Templates** - Embedded dalam aplikasi Go
- **Tailwind CSS** - Styling framework
- **Font Awesome** - Icons

### AI/ML
- **Hugging Face API** - Model inference
  - Translation models
  - Chat completion models
  - BERT masked language models

### Architecture Pattern
- **Clean Architecture** - Separation of concerns dengan layers:
  - Handler Layer (presentation)
  - Service Layer (business logic)
  - Model Layer (data structures)

---

## 📂 Struktur Proyek

```
ai-model-app/
├── main.go                 # Entry point aplikasi
├── go.mod                  # Go module dependencies
├── go.sum                  # Dependency checksums
├── .env                    # Environment variables (tidak di-commit)
│
├── handler/                # HTTP Request handlers
│   └── handler.go         # Implementation handler untuk semua endpoints
│
├── service/                # Business logic layer
│   └── service.go         # Service untuk komunikasi dengan Hugging Face API
│
├── model/                  # Data structures
│   ├── model.go           # Request payload models
│   └── dto/               # Data Transfer Objects
│       └── response.go    # Response structures
│
└── templates/              # HTML templates (embedded)
    ├── index.html         # Homepage
    ├── translate.html     # Translation page
    └── chat.html          # Chat page
```

### Penjelasan Struktur

#### **main.go**
Entry point aplikasi yang:
- Mengload environment variables
- Menginisialisasi service dan handler
- Mengkonfigurasi routing
- Menjalankan HTTP server

#### **handler/** 
Mengelola HTTP requests dan responses:
- `MaskModel()` - Endpoint POST untuk BERT mask prediction
- `TranslateModel()` - Endpoint GET untuk translation
- `ChatModel()` - Endpoint GET untuk AI chat

#### **service/**
Business logic untuk komunikasi dengan Hugging Face:
- `RequestHuggingface()` - Generic inference API request
- `RequestHuggingfaceChat()` - Chat completion API request

#### **model/**
Definisi struktur data:
- `Payload` - Request payload structure
- `Translation`, `Chat`, `Error` - Response DTOs

#### **templates/**
Halaman web dengan Tailwind CSS styling

---

## 📦 Prerequisites

Sebelum menjalankan aplikasi, pastikan Anda telah menginstall:

- **Go 1.21.5** atau versi lebih baru
  - Download dari: https://golang.org/dl/
  - Verifikasi: `go version`

- **Git** (opsional, untuk cloning repository)
  - Download dari: https://git-scm.com/downloads

- **Hugging Face Account & API Token**
  - Buat akun di: https://huggingface.co/
  - Generate token di: https://huggingface.co/settings/tokens
  - Pastikan token memiliki akses ke Inference Providers

---

## 🚀 Instalasi

### 1. Clone atau Download Repository

```bash
git clone <repository-url>
cd ai-model-app
```

Atau download ZIP dan extract ke folder project Anda.

### 2. Install Dependencies

```bash
go mod download
```

Ini akan menginstall semua dependencies yang didefinisikan di `go.mod`:
- `github.com/gin-gonic/gin` - Web framework
- `github.com/joho/godotenv` - Environment variable loader

### 3. Buat File .env

Buat file `.env` di root directory project:

```bash
# Windows
type nul > .env

# Linux/Mac
touch .env
```

---

## ⚙️ Konfigurasi

### Environment Variables

Edit file `.env` dan tambahkan Hugging Face API token Anda:

```env
HUGGINGFACE_TOKEN=hf_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

**Cara mendapatkan token:**
1. Login ke https://huggingface.co/
2. Pergi ke Settings → Access Tokens
3. Klik "New token"
4. Berikan nama dan pilih "read" scope
5. Copy token yang dihasilkan

**⚠️ PENTING:** Jangan commit file `.env` ke git! Pastikan `.env` ada di `.gitignore`

---

## 🎯 Cara Menjalankan

### Development Mode

```bash
go run .
```

Atau:

```bash
go run main.go
```

### Build & Run

```bash
# Build executable
go build -o ai-model-app.exe

# Run executable
./ai-model-app.exe  # Windows
./ai-model-app      # Linux/Mac
```

### Akses Aplikasi

Setelah aplikasi berjalan, buka browser dan akses:

```
http://localhost:8080
```

**Default Port:** 8080 (dapat diubah dengan environment variable `PORT`)

---

## 🌐 API Endpoints

### 1. Homepage
```
GET /
```
- **Deskripsi:** Menampilkan halaman utama dengan menu navigasi
- **Response:** HTML page

---

### 2. Translation
```
GET /translate?message={text}
```

**Parameters:**
- `message` (required) - Text dalam Bahasa Indonesia yang ingin diterjemahkan

**Example Request:**
```bash
curl "http://localhost:8080/translate?message=Selamat%20pagi"
```

**Response:** HTML page dengan hasil terjemahan

**Model Used:** `Helsinki-NLP/opus-mt-id-en`

---

### 3. AI Chat
```
GET /chat?message={text}
```

**Parameters:**
- `message` (required) - Pertanyaan atau pesan untuk AI

**Example Request:**
```bash
curl "http://localhost:8080/chat?message=Apa%20itu%20kecerdasan%20buatan?"
```

**Response:** HTML page dengan response dari AI dalam Bahasa Indonesia

**Models Used (with fallback):**
1. `Qwen/Qwen2.5-7B-Instruct:fastest` (primary)
2. `google/flan-t5-base` (fallback)
3. `HuggingFaceH4/zephyr-7b-beta` (fallback)
4. `tiiuae/falcon-7b-instruct` (fallback)

**Features:**
- Automatic prompt engineering (menambahkan "jelasin dalam bahasa indonesia")
- Multiple model fallback system
- Text sanitization untuk output yang bersih

---

### 4. Mask Model (BERT)
```
POST /mask
Content-Type: application/json
```

**Request Body:**
```json
{
  "inputs": "Paris is the [MASK] of France."
}
```

**Example Request:**
```bash
curl -X POST http://localhost:8080/mask \
  -H "Content-Type: application/json" \
  -d '{"inputs":"Paris is the [MASK] of France."}'
```

**Example Response:**
```json
[
  {
    "score": 0.9998,
    "token": 3007,
    "token_str": "capital",
    "sequence": "paris is the capital of france."
  }
]
```

**Model Used:** `bert-base-uncased`

---

## 🤖 Model AI yang Digunakan

### 1. Helsinki-NLP/opus-mt-id-en
- **Type:** Translation
- **Task:** Indonesian to English translation
- **Provider:** Helsinki-NLP
- **Use Case:** Terjemahan teks Indonesia → Inggris

### 2. Qwen/Qwen2.5-7B-Instruct
- **Type:** Chat/LLM
- **Task:** Conversational AI
- **Provider:** Qwen (Alibaba)
- **Parameters:** 7 Billion
- **Use Case:** Respons chat dan question-answering

### 3. google/flan-t5-base
- **Type:** Text-to-Text
- **Task:** General purpose text generation
- **Provider:** Google
- **Use Case:** Fallback untuk chat

### 4. HuggingFaceH4/zephyr-7b-beta
- **Type:** Chat LLM
- **Task:** Conversational AI
- **Provider:** HuggingFace H4
- **Use Case:** Fallback untuk chat

### 5. tiiuae/falcon-7b-instruct
- **Type:** Instruct LLM
- **Task:** Instruction following
- **Provider:** Technology Innovation Institute
- **Use Case:** Fallback untuk chat

### 6. bert-base-uncased
- **Type:** Masked Language Model
- **Task:** Fill-in-the-blank
- **Provider:** Google
- **Use Case:** Text completion/prediction

---

## 💡 Penggunaan

### 1. Translation Feature

1. Buka aplikasi di browser: `http://localhost:8080`
2. Klik tombol **"Go to Translate"**
3. Masukkan teks dalam Bahasa Indonesia
4. Klik tombol **"Translate"**
5. Hasil terjemahan akan muncul di sebelah kiri form

**Contoh:**
- Input: `Selamat pagi, apa kabar?`
- Output: `Good morning, how are you?`

---

### 2. Chat Feature

1. Dari homepage, klik tombol **"Go to Chat"**
2. Masukkan pertanyaan atau pesan Anda
3. Klik tombol **"Translate"** (button label perlu diperbaiki)
4. AI akan merespons dalam Bahasa Indonesia
5. Response akan tampil di panel kiri

**Contoh:**
- Input: `Jelaskan apa itu machine learning`
- Output: AI akan menjelaskan konsep machine learning dalam Bahasa Indonesia

---

### 3. Mask Model API

Gunakan tools seperti Postman, cURL, atau integrate ke aplikasi Anda:

```bash
curl -X POST http://localhost:8080/mask \
  -H "Content-Type: application/json" \
  -d '{
    "inputs": "The capital of France is [MASK]."
  }'
```

---

## 🧪 Testing

### Run Tests

```bash
go test ./...
```

### Test Individual Packages

```bash
# Test handler
go test ./handler -v

# Test service
go test ./service -v

# Test models
go test ./model -v
```

### Manual Testing

#### Test Translation Endpoint
```bash
curl "http://localhost:8080/translate?message=Halo%20dunia"
```

#### Test Chat Endpoint
```bash
curl "http://localhost:8080/chat?message=Siapa%20presiden%20Indonesia?"
```

#### Test Mask Endpoint
```bash
curl -X POST http://localhost:8080/mask \
  -H "Content-Type: application/json" \
  -d '{"inputs":"Machine [MASK] is a subset of AI."}'
```

---

## 🐛 Troubleshooting

### Error: "HUGGINGFACE_TOKEN not set"
**Solusi:** Pastikan file `.env` sudah dibuat dan berisi token yang valid

### Error: "Model is currently loading"
**Solusi:** Model Hugging Face sedang cold start. Tunggu beberapa detik dan coba lagi

### Error: "All chat models are unavailable"
**Solusi:** 
1. Cek koneksi internet
2. Verifikasi token memiliki akses ke Inference Providers
3. Cek status Hugging Face API: https://status.huggingface.co/

### Server tidak bisa diakses
**Solusi:**
1. Pastikan port 8080 tidak digunakan aplikasi lain
2. Cek firewall settings
3. Gunakan `localhost` atau `127.0.0.1` di browser

---

## 📈 Future Improvements

- [ ] Add user authentication
- [ ] Implement rate limiting
- [ ] Add more AI models (image generation, speech-to-text)
- [ ] Database integration for chat history
- [ ] API documentation with Swagger
- [ ] Docker containerization
- [ ] Unit tests coverage increase
- [ ] WebSocket for real-time chat
- [ ] Multi-language support
- [ ] Response caching for better performance

---

## 👨‍💻 Developer

**Adhitama Wichaksono**

Proyek ini dibuat sebagai bagian dari program **SIKM Batch 6 House BE7** di Ruangguru Camp (2024).

### Connect with me:
- 🐙 GitHub: adhitamaw
- 💼 LinkedIn: https://www.linkedin.com/in/adhitama-wichaksono-15b56b199/
- 📧 Email: adhit1312@gmail.com

---

## 🤝 Contributing

Contributions, issues, and feature requests are welcome!

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

---


## 🙏 Acknowledgments

- **Ruangguru** - Platform untuk belajar dan berkembang
- **SIKM Batch 6 House BE7** - Tim dan mentor
- **Hugging Face** - AI model infrastructure
- **Gin Framework** - Excellent Go web framework
- **Tailwind CSS** - Beautiful UI styling

---

## 📚 Resources

- [Go Documentation](https://golang.org/doc/)
- [Gin Framework](https://gin-gonic.com/docs/)
- [Hugging Face API](https://huggingface.co/docs/api-inference/index)
- [Tailwind CSS](https://tailwindcss.com/docs)

---

<div align="center">
  <p>Dibuat oleh Adhitama Wichaksono</p>
  <p>© 2024 AI Model App - SIKM Batch 6 House BE7</p>
</div>
