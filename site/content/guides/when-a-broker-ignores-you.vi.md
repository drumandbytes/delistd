---
title: "Khi nhà môi giới phớt lờ quý vị"
description: "Khi một nhà môi giới dữ liệu phớt lờ yêu cầu của quý vị: thời hạn, bằng chứng cần giữ và cách khiếu nại lên cơ quan giám sát, cùng những điều cần mong đợi."
---

Hầu hết các nhà môi giới tuân thủ ngay khi yêu cầu đến nơi: bản thân yêu cầu, cùng trách nhiệm pháp lý mà nó tạo ra, đã đủ tác dụng. Một số thì không; khi đó hãy làm theo các bước dưới đây.

## 1. Nắm rõ thời hạn

- GDPR (EU/EEA): một tháng kể từ ngày bên kiểm soát nhận được yêu cầu.
  Có thể gia hạn thêm tối đa hai tháng, chỉ khi họ đã thông báo cho quý vị, kèm lý
  do, trong tháng đầu tiên.
- UK GDPR: tương tự, một tháng, có thể gia hạn thêm hai tháng.
- CCPA (California): 45 ngày, có thể gia hạn một lần lên tổng cộng 90 ngày nếu có
  thông báo.
- Các luật khác của các bang Mỹ: thường là 45 ngày (một số là 30), thường kèm một
  lần gia hạn.

Một tin nhắn tự động kiểu “chúng tôi đã nhận được email của quý vị” không phải là
phản hồi. Nhà môi giới bị coi là quá hạn khi hết thời gian đó mà không có câu trả lời thực chất, không có xác nhận đã xóa và không có lời từ chối kèm lý do.

## 2. Giữ bằng chứng

Chạy `delistd export`. Lệnh này tạo một tài liệu duy nhất cho mỗi nhà môi giới: đã
gửi gì và khi nào, bản sao của yêu cầu, mọi phản hồi cùng ngày nhận, giai đoạn
hiện tại trong quy trình, và một danh sách rõ ràng các bên kiểm soát **đã quá hạn
mà không có phản hồi thực chất**. Thời hạn được tính từ lần gửi đầu tiên sau phản hồi thực chất gần nhất của nhà môi giới; các lần tự động gửi lại không làm thời hạn bắt đầu lại. `--format html` in ra PDF gọn gàng để đính kèm
vào đơn khiếu nại.

Đơn khiếu nại sẽ mạnh hơn nếu quý vị chứng minh được:

- yêu cầu gốc (ngày, người nhận, toàn văn);
- bằng chứng yêu cầu đã được gửi đến (thư không bị trả lại, hoặc một phản hồi trích
  dẫn nó);
- mọi xác nhận hoặc phản hồi một phần, kèm ngày tháng;
- ngày hết hạn;
- với lời từ chối: lý do họ nêu, để quý vị có thể chỉ ra vì sao lý do đó không đứng
  vững.

`delistd export` tổng hợp tất cả những thứ này trừ biên nhận gửi thư gốc từ nhà
cung cấp email của quý vị; hãy giữ cả thứ đó nữa.

## 3. Chọn đúng cơ quan giám sát

Theo Điều 77 GDPR, quý vị có thể nộp đơn khiếu nại lên cơ quan bảo vệ dữ liệu của
quốc gia EU/EEA nơi quý vị sống, nơi quý vị làm việc, hoặc nơi xảy ra hành vi vi phạm,
tùy quý vị chọn. [Trang các cơ quan](/vi/authorities/) liệt kê tất cả các cơ quan đó;
`delistd export` cũng nêu tên cơ quan của quốc gia quý vị.

- Nhà môi giới xuyên biên giới: quý vị vẫn nộp cho cơ quan *tại địa phương* của mình.
  Với một công ty hoạt động ở nhiều nước EU, cơ quan đó phối hợp với cơ quan “chủ
  trì” của nhà môi giới theo cơ chế một cửa; quý vị không phải tự tìm hiểu đó là cơ
  quan nào hay nộp đơn ở nước ngoài.
- Đức: với khiếu nại chống lại một công ty tư nhân, hãy gửi đến cơ quan giám sát
  của chính bang (Land) của quý vị, không phải BfDI liên bang. Trang web của BfDI có
  liên kết đến danh sách 16 cơ quan cấp bang.
- Vương quốc Anh: khiếu nại lên ICO tại
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Nộp đơn khiếu nại

Mọi cơ quan đều nhận khiếu nại miễn phí, phần lớn qua biểu mẫu trực tuyến. Hãy kèm theo:

- thông tin nhận dạng và liên hệ của quý vị;
- tên nhà môi giới và (nếu biết) địa chỉ;
- quý vị đã yêu cầu gì và khi nào, và rằng quý vị dựa vào Điều 17;
- họ đã làm hoặc không làm gì, kèm ngày tháng;
- tệp PDF từ `delistd export` và hồ sơ thư của quý vị làm tài liệu đính kèm;
- điều quý vị muốn: một lệnh buộc họ xóa dữ liệu của quý vị và xác nhận việc đó.

Quý vị không cần luật sư, và không cần phải chịu một thiệt hại cụ thể nào.

## 5. Điều cần mong đợi

- Cơ quan phải thông báo cho quý vị về tiến độ trong vòng ba tháng, và quý vị có thể
  khởi kiện ra tòa (Điều 78) nếu họ im lặng hoặc bác vụ việc mà không có lý do
  chính đáng.
- Kết quả dao động từ một lá thư gửi nhà môi giới (thường tự nó đã đủ), đến một
  lệnh xóa có tính ràng buộc, đến một khoản phạt.
- Phần lớn các cơ quan xử lý chậm; vụ việc có thể kéo dài từ một đến vài năm. Nhưng
  một đơn khiếu nại đang mở tự nó đã là áp lực với công ty, và nhiều nhà môi giới
  giải quyết yêu cầu của cá nhân ngay khi cơ quan liên hệ.

## 6. Bồi thường

Điều 82 GDPR trao quyền được bồi thường cho thiệt hại vật chất *hoặc* phi vật chất
(kể cả đau khổ tinh thần) do vi phạm gây ra. Yêu cầu bồi thường được giải quyết
qua tòa dân sự thông thường của nước quý vị, thường theo thủ tục giải quyết tranh
chấp nhỏ. Số tiền được tuyên cho một yêu cầu xóa bị phớt lờ đơn lẻ là khiêm tốn,
nhưng lựa chọn này vẫn tồn tại.

## 7. noyb và các con đường tập thể

[noyb.eu](https://noyb.eu) công bố các mẫu đơn khiếu nại dùng sẵn, và đôi khi trực
tiếp nhận các vụ việc mang tính chiến lược. Một số quốc gia cũng cho phép các tổ
chức bảo vệ người tiêu dùng hoặc quyền riêng tư khởi kiện đại diện theo Điều 80.

## 8. Hoa Kỳ

- California: báo cáo doanh nghiệp không phản hồi cho Cơ quan Bảo vệ Quyền riêng tư
  California (CPPA) hoặc Tổng chưởng lý bang.
- Các bang khác: khiếu nại gửi đến văn phòng Tổng chưởng lý bang; nhìn chung không
  có quyền khởi kiện riêng đối với việc không thực hiện xóa dữ liệu.
- Đạo luật DELETE của California: cư dân có thể gửi một yêu cầu xóa đến mọi nhà môi
  giới dữ liệu đã đăng ký thông qua nền tảng DROP của bang
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Các nhà môi giới phải xử
  lý yêu cầu từ ngày 1 tháng 8 năm 2026 và có 45 ngày để xóa sau khi đối chiếu
  khớp. Hãy dùng nó trước, rồi mới đeo bám từng nhà môi giới phớt lờ quý vị.

---

*Không nội dung nào ở đây là tư vấn pháp lý. Quý vị chịu trách nhiệm về những gì quý vị
nộp cho bất kỳ cơ quan nào.*
