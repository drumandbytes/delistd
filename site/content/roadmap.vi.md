---
title: "Lộ trình"
description: "Delistd sẽ làm gì tiếp theo, đang cân nhắc gì và đã phát hành gì. Các chủ đề không kèm ngày."
---

Đây là danh sách ý định không có ngày tháng, và không mục nào là lời hứa. Danh sách này nêu những gì dự án định làm và không định làm trong khoảng một năm tới. Những gì đã phát hành nằm trong [nhật ký thay đổi](/changelog/). Ý tưởng và lượt bình chọn được hoan nghênh tại [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Tiếp theo: phiên bản 4.0

Một bản phát hành chính, vì cả hai mục dưới đây sẽ trở thành một phần của [cam kết ổn định](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Danh sách nhà môi giới như một bản phát hành dữ liệu.** Hiện nay danh sách là một tệp YAML tải từ nhánh chính. Kế hoạch:

- Danh sách nhà môi giới, danh sách kiểm tra xóa tài khoản và danh sách cơ quan bảo vệ dữ liệu được công bố dưới dạng các bản phát hành có ngày, có phiên bản và có chữ ký. YAML vẫn là nguồn để người đóng góp chỉnh sửa; CI biên dịch nó thành một gói gọn nhẹ.
- Cập nhật trở thành “tải bản phát hành mới”, kèm ghi chú những gì đã đổi, và không còn cần phiên bản ứng dụng mới.
- Một thông báo tùy chọn khi có danh sách mới. Mặc định tắt và chỉ hỏi một lần. Bật lên nghĩa là ứng dụng tải một tệp nhỏ nhiều nhất một lần mỗi ngày, và [trang quyền riêng tư](/vi/privacy/) sẽ nói rõ điều đó. Nếu không bật, sẽ không có gì được liên hệ trừ khi bạn nhấn nút cập nhật.

**Máy chủ MCP không còn thử nghiệm.** `delistd mcp` sẽ ổn định khi được khóa bằng một bài kiểm thử và đã trụ qua một bản phát hành: một kiểm thử bề mặt và một kiểm thử tính di động của lược đồ cố định tên công cụ, đối số và lược đồ, và một job CI kiểm tra nó bằng một máy khách thứ hai. Cho đến lúc đó nó nằm ngoài cam kết.

## Không có kế hoạch

- **Phiên bản chạy trên máy chủ của chúng tôi.** Không có tài khoản, đồng bộ hay telemetry, và dự án không bao giờ nhận dữ liệu của bạn. Một dịch vụ giữ thông tin của bạn sẽ phá vỡ điều đó, nên Delistd vẫn là thứ bạn tự chạy.
- **Bất cứ thứ gì tự liên hệ với dự án.** Lần kiểm tra gửi ra ngoài tùy chọn duy nhất trong lộ trình là thông báo danh sách nhà môi giới ở trên, và nó tắt theo mặc định.

## Đang cân nhắc

- **Một hệ thống thiết kế.** Một bộ thành phần và token được ghi chép, một trang hướng dẫn phong cách hiển thị từng thành phần ở mọi trạng thái, và kiểm tra khả năng truy cập trong CI. Giao diện đã có sẵn các phần này; việc này sẽ ghi lại và giữ chúng nhất quán.
- **Tùy chọn giao diện.** Thêm lựa chọn về cách giao diện trông và hoạt động. Cụ thể là gì vẫn còn bỏ ngỏ; hãy cho chúng tôi biết trong Discussions.
- **Mac App Store, iPhone và iPad.** Đang tìm hiểu. Một ứng dụng Mac chạy trong sandbox bao quanh giao diện web có thể hạn chế tự động hóa trình duyệt và các lần chạy theo lịch. iPhone và iPad khó hơn: iOS không cho ứng dụng chạy nền như cách Delistd theo dõi hộp thư của bạn, nên đó sẽ là một ứng dụng khác chứ không phải bản chuyển đổi. Hiện tại đây là nghiên cứu. Bản tải xuống có chữ ký và được công chứng (notarized) ngoài cửa hàng sẽ đến trước; bản thân cửa hàng vẫn chỉ là nghiên cứu.

## Mới phát hành

- Thư cho Vương quốc Anh và Hồng Kông, để mỗi nước trong 19 nước có luật bảo vệ dữ liệu riêng nhận được thư theo đúng luật của mình (3.7).
- Thư nhắc khi một nhà môi giới chưa trả lời đến hạn, gồm cả bản KVKK tiếng Thổ Nhĩ Kỳ, và tùy chọn chỉ gửi tên, email và quốc gia của bạn.
- Phản hồi từ tên miền khác, hoặc từ tên miền phụ của chính nhà môi giới, được ghép với đúng yêu cầu. Phản hồi không khớp với yêu cầu nào được liệt kê để bạn tự gắn một phản hồi vào một nhà môi giới, trong ứng dụng và qua MCP.
- Thêm nhà môi giới ở Vương quốc Anh, thêm ba cơ quan (Indonesia, Đài Loan, Hồng Kông) và cảnh báo về khiếu nại, như quy tắc nộp đơn của Thổ Nhĩ Kỳ và Nhật Bản, bằng ngôn ngữ của bạn.
- Kiểm tra bố cục trong CI, tải trang web và ứng dụng ở cả 35 ngôn ngữ và báo lỗi khi văn bản bị cắt hoặc tràn.
- Các phản hồi yêu cầu ID quảng cáo di động được gắn cờ, và bạn có thể trả lời mà không gửi nó cho ai khác (3.5).
- Danh sách kiểm tra xóa tài khoản, kèm liên kết tới trang xóa của từng dịch vụ.
- [Bản demo tương tác](/try/vi/) với dữ liệu hư cấu, bằng 35 ngôn ngữ.
