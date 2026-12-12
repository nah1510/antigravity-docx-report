# docx-report (Antigravity Plugin — Go)

Plugin tạo báo cáo Word (`.docx`) tốc độ cao dành cho Antigravity trên Ubuntu, viết bằng **Go standard library** (không cần thư viện ngoài, biên dịch ra 1 binary duy nhất) kèm bộ **Skill + Rules** chuẩn hóa văn phong tự nhiên.

## Tính năng
- **MCP Tool `build_docx`**: Tạo file `.docx` chuẩn OOXML (Times New Roman 12pt, lề 2cm, heading, đoạn văn, bảng biểu tô header, code block, chèn ảnh PNG/JPG tự giữ đúng tỉ lệ).
- **MCP Tool `lint_docx`**: Kiểm tra XML hợp lệ, đếm ảnh nhúng và phát hiện dấu `;` hoặc `•` sót lại.
- **Skill `docx-report` & `rules/AGENTS.md`**: Giữ văn phong tự nhiên, tiêu đề bám sát đề, không dùng `;` ngắt câu hay `•` đầu dòng.

## Cấu trúc thư mục
```text
docx-report-plugin/
├── plugin.json
├── README.md
├── install.sh
├── install.ps1
├── uninstall.sh
├── uninstall.ps1
├── mcp/
│   ├── go.mod
│   ├── docx_engine.go
│   └── main.go
├── skills/
│   └── docx-report/
│       └── SKILL.md
└── rules/
    └── AGENTS.md
```

## Cài đặt trên Ubuntu
```bash
git clone https://github.com/nah1510/antigravity-docx-report.git
cd antigravity-docx-report
chmod +x install.sh uninstall.sh
./install.sh
```

Gỡ cài đặt:
```bash
./uninstall.sh
```

## Cài đặt trên Windows (PowerShell)
Cần cài sẵn Go (`winget install GoLang.Go` hoặc tải từ https://go.dev/dl/).

```powershell
git clone https://github.com/nah1510/antigravity-docx-report.git
cd antigravity-docx-report
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

Gỡ cài đặt:
```powershell
powershell -ExecutionPolicy Bypass -File .\uninstall.ps1
```
