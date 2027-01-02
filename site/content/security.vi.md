---
title: "Mô hình bảo mật và quyền riêng tư"
description: "Delistd lưu gì, điều gì rời khỏi máy tính của quý vị, mật khẩu email được bảo vệ ra sao và những kiểm tra áp dụng cho phản hồi của nhà môi giới, liên kết và bản cập nhật danh sách."
---

Bản dịch này chỉ nhằm tiện theo dõi; bản tiếng Anh mới là bản có giá trị pháp lý.

Delistd chạy trên máy tính của chính quý vị. Trang này nêu những gì nó lưu giữ, những gì nó gửi đi và cách nó xử lý dữ liệu đầu vào mà nó không thể tin cậy. Các kiểm tra được mô tả đều nằm trong mã nguồn.

## Điều gì rời khỏi máy tính của quý vị

- Email yêu cầu xóa được gửi từ tài khoản email của quý vị đến các nhà môi giới. Delistd đọc phản hồi bằng cách đăng nhập vào hộp thư của chính quý vị. Nếu quý vị bật bản sao (mặc định tắt), mỗi email cũng được gửi đến địa chỉ của chính quý vị.
- Biểu mẫu từ chối và liên kết xác nhận được mở trên trang web của chính nhà môi giới.
- GitHub nhận một yêu cầu lấy danh sách nhà môi giới công khai khi quý vị yêu cầu cập nhật. Không có thông tin nào của quý vị được gửi đi. Nếu quý vị bật thông báo về danh sách mới (mặc định tắt), Delistd cũng hỏi mỗi ngày một lần. Trợ lý AI được kết nối với Delistd cũng có thể hỏi.
- Tài khoản Outlook.com đăng nhập trực tiếp với Microsoft.
- Không có gì được gửi đến dự án Delistd. Không có tài khoản, đồng bộ hay telemetry.

## Điều gì được lưu trữ

Hồ sơ, cài đặt và lịch sử của quý vị là các tệp dưới `~/.delistd`. Tệp cấu hình chỉ mình quý vị đọc được. Mật khẩu email được mã hóa bằng một khóa gắn với máy và người dùng của quý vị, nên tệp sao chép sang nơi khác sẽ không dùng được. Quý vị có thể thêm cụm mật khẩu; khi đó mật khẩu không thể giải mã nếu thiếu nó, và không có cách khôi phục nếu quý vị quên. Các đánh dấu của quý vị trên danh sách kiểm tra xóa tài khoản được lưu trong cơ sở dữ liệu lịch sử và không bao giờ nằm trong tệp cấu hình.

## Giao diện web

Nó chỉ lắng nghe trên localhost và không có đăng nhập. Nó từ chối các yêu cầu tới tên máy chủ khác và các yêu cầu do trang web khác khởi tạo. Nếu quý vị chạy nó trong container, hãy chỉ công bố cổng trên `127.0.0.1`.

## Phản hồi không đáng tin

- Một phản hồi nghe như "đã xong" hoặc "chúng tôi không lưu dữ liệu nào về quý vị" chỉ thay đổi trạng thái của yêu cầu khi máy chủ thư nhận đã xác nhận người gửi (kết quả DMARC hoặc DKIM đạt) hoặc phản hồi trích dẫn thư quý vị đã gửi. Nếu không, nó được giữ lại để quý vị đọc và đánh dấu để xem xét.
- Thông báo thư trả về không có bằng chứng như vậy không bao giờ được dùng để tự động gỡ địa chỉ của một nhà môi giới.
- Với nhiều hồ sơ trên cùng một hộp thư, phản hồi được xếp vào hồ sơ có thư mà nó trích dẫn.
- Liên kết xác nhận chỉ được mở nếu dùng `https`, trỏ đến tên miền của chính nhà môi giới đã gửi và vẫn ở đó qua mọi lần chuyển hướng. Biểu mẫu chỉ được điền trên các trang `https` của chính nhà môi giới.

## Danh sách nhà môi giới

Các bản cập nhật đều có chữ ký. Delistd từ chối những danh sách không được ký bằng khóa của mình, và không thể tắt bước kiểm tra này. Danh sách quyết định dữ liệu của quý vị được gửi email đến đâu. Bản cập nhật được kiểm tra trước khi thay thế bất cứ thứ gì, và Delistd từ chối bản cập nhật trong đó hơn 20% nhà môi giới hiện có đã đổi địa chỉ email, liên kết từ chối hoặc trang web (hoặc được thêm hay bị xóa), trừ khi quý vị dùng `--force`. Sau khi quý vị nâng cấp Delistd, danh sách tích hợp trong phiên bản mới được ưu tiên hơn bản tải cũ cho đến khi quý vị cập nhật lại.

## Giới hạn gửi

Giới hạn hằng ngày (mặc định 450) được tính cho cả hộp thư: các hồ sơ gửi từ cùng một tài khoản dùng chung giới hạn đó, email xóa tài khoản cũng vậy. Delistd dừng lại sau ba lần xác thực thất bại liên tiếp.

Chi tiết đầy đủ nằm trong [tài liệu bảo mật](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Để báo cáo sự cố, hãy mở một [issue trên GitHub](https://github.com/drumandbytes/delistd/issues) hoặc viết thư đến {{< param supportEmail >}}.

## Báo cáo lỗ hổng bảo mật

Đừng mở issue công khai cho một lỗ hổng bảo mật. Hãy dùng [báo cáo lỗ hổng riêng tư](https://github.com/drumandbytes/delistd/security/advisories/new) trên GitHub hoặc gửi email đến contact@drumandbytes.com. Quý vị nhận được xác nhận trong 5 ngày làm việc và đánh giá ban đầu trong 10 ngày. Các bản sửa được ghi công trong ghi chú phát hành. Chính sách đầy đủ nằm trong [chính sách bảo mật của Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Tuyệt đối không đính kèm mật khẩu hay token.
