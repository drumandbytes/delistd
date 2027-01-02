---
title: "Yêu cầu các nhà môi giới dữ liệu quảng cáo gỡ dữ liệu của quý vị"
description: "Vô số nhà môi giới adtech và bổ sung dữ liệu ít tên tuổi chuyên mua bán ID thiết bị và thông tin liên hệ của quý vị, và lý do một email viết cẩn thận dùng được cho phần lớn trong số họ."
---

Phần lớn các công ty trong [danh bạ nhà môi giới](/vi/brokers/) không phải là trang
tìm kiếm người; họ là **nhà môi giới quảng cáo và bổ sung dữ liệu**: họ mua, bổ sung thông tin và bán lại hồ sơ tiếp thị (sở thích, ý định mua hàng, vị trí gần đúng, đặc
điểm hộ gia đình) cho nhà quảng cáo và các công ty dữ liệu khác.

Họ hiếm khi có trang “xóa tôi” bắt mắt. Nhưng cùng một bộ luật vẫn áp dụng, và
cùng một email dùng được cho gần như tất cả.

## Cách tiếp cận

Hãy gửi cho từng nhà môi giới một yêu cầu xóa theo GDPR (EU/EEA) hoặc một yêu cầu
xóa theo CCPA (California). Delistd làm việc này hàng loạt: đó là mục đích của
`delistd send`, hoặc quý vị có thể gửi thủ công bằng `delistd draft` / `delistd send --manual`.

Với nhà môi giới mà Delistd không có email hoạt động, hãy xem trên trang web của
công ty có trang về quyền riêng tư hoặc “lựa chọn về quyền riêng tư của quý vị”
hay không; các công ty adtech thuộc phạm vi luật các bang của Mỹ ngày càng hay có
trang này.

## Điều cần mong đợi

- Nhiều bên sẽ không phản hồi gì, nhưng vẫn có nghĩa vụ xử lý.
- Một số sẽ nói rằng họ “không nhận ra” quý vị vì họ dựa vào cookie hoặc ID thiết
  bị, không dựa vào tên của quý vị. Nếu quý vị không mang mã định danh theo dõi của họ
  (ví dụ quý vị chặn cookie của bên thứ ba), có thể thật sự không có gì gắn với tên
  quý vị, nhưng yêu cầu vẫn buộc họ phải kiểm tra.
- Một vài bên sẽ yêu cầu quý vị dùng một biểu mẫu cụ thể. Hãy làm theo.

## ID thiết bị và ID quảng cáo {#device-ids}

Một số công ty quảng cáo nhận biết điện thoại, TV hoặc trình duyệt của quý vị chủ yếu qua một số ID. Họ không cho biết có lưu tên hay địa chỉ email của quý vị, nên Delistd không gửi email cho họ. Quý vị cần thao tác ngay trên thiết bị, theo thứ tự sau.

1. Để dữ liệu được xóa, trước tiên hãy mở liên kết của công ty bên dưới trên thiết bị hoặc trình duyệt liên quan. Biểu mẫu sẽ đọc ID tại đó hoặc yêu cầu quý vị nhập ID quảng cáo.
2. Sau đó chặn việc theo dõi tiếp theo. iPhone: Cài đặt → Quyền riêng tư & Bảo mật → Theo dõi, tắt "Cho phép ứng dụng yêu cầu theo dõi". Android: Cài đặt → Quyền riêng tư → Quảng cáo, xóa ID quảng cáo.
3. Trên TV thông minh, tắt cá nhân hóa quảng cáo và dữ liệu xem. Trong trình duyệt, chặn cookie của bên thứ ba và xóa cookie hiện có.

Nếu quý vị xóa ID hoặc cookie trước, công ty có thể không còn tìm được dữ liệu cũ. Một số công ty chỉ cho phép từ chối, không xóa dữ liệu.

### Công ty

{{< device-id-vendors >}}
