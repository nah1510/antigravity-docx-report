---
name: docx-report
description: Tạo và kiểm tra file báo cáo Word (.docx) nhanh chóng bằng MCP tool build_docx và lint_docx, tuân thủ văn phong tự nhiên của sinh viên.
---

# Hướng dẫn tạo báo cáo Word (.docx)

Khi người dùng yêu cầu tạo hoặc cập nhật báo cáo `.docx`:

1. **Gọi trực tiếp MCP tool `build_docx`** với cấu trúc:
   - `output_path`: đường dẫn tuyệt đối file `.docx`
   - `title`: tiêu đề chính
   - `subtitle`: phụ đề (nếu có)
   - `blocks`: danh sách các khối theo thứ tự:
     - `{"type": "heading", "level": 1|2|3, "text": "..."}`
     - `{"type": "paragraph", "text": "...", "bold": false, "italic": false}`
     - `{"type": "table", "rows": [["Col1", "Col2"], ["...", "..."]], "col_widths": [4500, 4500]}`
     - `{"type": "code", "lines": ["line 1", "line 2"]}`
     - `{"type": "image", "path": "/abs/path/to/img.png", "width_inches": 6.2, "caption": "Hình 1: ..."}`

2. **Quy chuẩn văn phong bắt buộc**:
   - Không dùng dấu `;` để ngắt câu, không dùng dấu `•` đầu dòng, không dùng dấu gạch ngang dài `—` (em-dash).
   - Viết theo giọng báo cáo đã hoàn thành, ngắn gọn, tự nhiên như sinh viên tự viết. Không dùng giọng hướng dẫn ("cần chọn...", "bấm nút..."), không dùng tiêu đề rập khuôn.
   - Bỏ các cụm sáo rỗng kiểu AI ("trong bối cảnh...", "không chỉ... mà còn...", "đóng vai trò then chốt...", "có thể thấy rằng...", "nhìn chung...", "tóm lại...", "cải thiện rõ rệt..."), thay bằng động từ trực tiếp và đi thẳng vào số liệu, kết quả.
   - Mỗi đoạn giữ một ý chính, câu dài quá khoảng 35 từ nên tách làm hai câu ngắn.
   - Giữ nguyên 100% số liệu, tên riêng và kết quả thực nghiệm gốc, không tự bịa thêm.
   - Heading phải ngắn gọn như sinh viên Việt viết: chỉ ghi `Bài 1`, `Bài 2`, `Bài 3`, `1. Dữ liệu`, `2. Kết quả`. Không viết dài dòng kiểu `PHẦN I: BÀI 1 (TẬP DỮ LIỆU ...)`.
   - Khi viết code nộp kèm báo cáo, không để lại comment kiểu giải thích của AI.

3. **Xác nhận sau khi tạo**:
   - `build_docx` tự động gọi `lint_docx` và trả về `lint.ok` cùng `lint.warnings` (nếu phát hiện cụm từ kiểu AI). Nếu `lint.ok` là `false` hoặc có cảnh báo sáo rỗng, sửa lại ngay rồi chạy lại.
