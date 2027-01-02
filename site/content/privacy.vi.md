---
title: "Quyền riêng tư"
description: "Trang web này thu thập gì (số lượt truy cập tổng hợp, không cookie), công cụ Delistd trên máy của quý vị không thu thập gì (không có thông tin nào về việc quý vị sử dụng đến được chỗ chúng tôi), và Drumandbytes OÜ lưu giữ gì khi quý vị yêu cầu hỗ trợ thiết lập có phí."
---

Bản dịch này chỉ nhằm tiện theo dõi; bản tiếng Anh mới là bản có giá trị pháp lý.

Có ba thứ khác nhau nằm dưới cái tên này, và câu trả lời cho từng thứ rất khác nhau: công cụ và trang web này, gần như không thu thập gì, và dịch vụ thiết lập có phí tùy chọn, có lưu giữ một số thông tin của quý vị.

## Công cụ

Delistd chạy trên chính máy của quý vị. Hồ sơ của quý vị, các nhà môi giới quý vị đã liên hệ và
mọi phản hồi quý vị đã nhận đều nằm trong một cơ sở dữ liệu cục bộ trên máy đó. Các yêu cầu xóa
đi thẳng từ tài khoản thư của quý vị đến nhà môi giới.

Không có gì được gửi cho chúng tôi. Không có tài khoản, không đồng bộ, không telemetry, và không
có máy chủ nào của chúng tôi nằm trên đường đi. Chúng tôi không thể cho quý vị biết có bao nhiêu người dùng Delistd, hay
họ đã viết cho những nhà môi giới nào, vì chúng tôi không bao giờ nhận được bất kỳ thông tin nào trong số đó.

Điều này xuất phát từ cách công cụ được xây dựng, và quý vị có thể tự kiểm chứng trong mã nguồn.

### Điều gì rời khỏi máy của quý vị

Đây là những kết nối duy nhất Delistd thực hiện. Mỗi kết nối đều thấy được trong mã nguồn.

| Đến | Nhận được gì | Khi nào |
| --- | --- | --- |
| Nhà cung cấp email của quý vị | Email yêu cầu xóa quý vị gửi (SMTP) và một lần đăng nhập để đọc phản hồi (IMAP). Nếu quý vị bật bản sao (mặc định tắt), mỗi email cũng được gửi đến địa chỉ của chính quý vị | Khi quý vị gửi hoặc kiểm tra phản hồi |
| Các nhà môi giới dữ liệu | Chính yêu cầu: tên của quý vị và thông tin quý vị đã nhập, qua email từ hộp thư của chính quý vị. Biểu mẫu từ chối và liên kết xác nhận mở trên trang của nhà môi giới | Khi quý vị gửi, điền biểu mẫu hoặc xác nhận liên kết |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Một lần tải danh sách nhà môi giới công khai. Không có thông tin nào của quý vị; yêu cầu chỉ ghi `delistd-update-brokers` | Chỉ khi quý vị chạy `delistd update` hoặc nhấn nút trong Cài đặt. Nếu quý vị bật thông báo về danh sách mới (mặc định tắt), Delistd cũng hỏi mỗi ngày một lần. Trợ lý AI được kết nối với Delistd cũng có thể hỏi. |
| Microsoft | Việc đăng nhập, cho tài khoản Outlook.com, Hotmail và Live | Khi đăng nhập và khi token được làm mới |
| Trợ lý AI của quý vị | Những gì các công cụ trả về, nếu quý vị chạy `delistd mcp` và phê duyệt một lô | Chỉ khi `delistd mcp` đang chạy |

Không có gì khác được liên hệ. Delistd không kiểm tra phiên bản mới, không tải phông chữ hay script từ trang khác và không gửi báo cáo sự cố. [Mô hình bảo mật và quyền riêng tư](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) nêu rõ từng điểm này được thực thi ở đâu trong mã nguồn.

### Đăng nhập vào Outlook.com

Microsoft chỉ chấp nhận OAuth cho các tài khoản Outlook.com, Hotmail và Live. Nếu quý vị dùng cách đăng nhập đó, quý vị phê duyệt Delistd tại trang của chính Microsoft và máy tính của quý vị trao đổi trực tiếp với Microsoft. Thông tin đăng nhập (refresh token) được lưu trên máy tính của quý vị, mã hóa như một mật khẩu, và chỉ dùng để gửi các yêu cầu của quý vị và đọc phản hồi. Drumandbytes đã đăng ký ứng dụng “Delistd” với Microsoft nhưng không nhận token, không nhận thư và không nhận danh sách ai đã đăng nhập. Microsoft, với tư cách nhà cung cấp tài khoản của quý vị, xử lý việc đăng nhập theo điều khoản quyền riêng tư của chính họ. Trên trang phê duyệt, Microsoft hiển thị ứng dụng là của nhà phát hành đã được xác minh (Drumandbytes OÜ). Quý vị có thể thu hồi Delistd bất cứ lúc nào trong phần quyền ứng dụng của tài khoản Microsoft.

## Trang web này

Trang web gồm các trang tĩnh do Cloudflare Pages phục vụ. Cloudflare đứng trước
trang web và lưu hai loại số liệu tổng hợp:

- Lượt xem trang (Cloudflare Web Analytics): những trang nào được truy cập, xấp xỉ
  bao nhiêu lần, và nguồn giới thiệu.
- Lượt giới thiệu: trang web hoặc liên kết nào đã dẫn đến một lượt truy cập: tên
  của trang giới thiệu (hoặc một thẻ ngắn mà chúng tôi thêm vào các liên kết của mình)
  và đường dẫn trang, không kèm chuỗi truy vấn. Được giữ trong ba tháng.

Cả hai đều không đặt cookie, không dùng mã định danh xuyên trang và không lưu địa chỉ
IP của quý vị. Chúng tôi không có cách nào nhận diện riêng quý vị trong đó, và đó cũng là lý do
không có biểu ngữ cookie nào để quý vị phải nhấp qua.

Có một bên xử lý tham gia vào việc phục vụ trang này cho quý vị:

| Ai | Họ thấy gì | Vì sao |
| --- | --- | --- |
| Cloudflare | Địa chỉ IP và tiêu đề yêu cầu của quý vị, như mọi máy chủ web | Phục vụ trang web, số liệu khách truy cập tổng hợp |

## Thiết lập và hỗ trợ có phí

Công cụ và trang web này không bao giờ thấy thông tin đăng nhập hay phản hồi từ nhà môi giới của quý vị. Nếu quý vị yêu cầu [Drumandbytes OÜ](/vi/support/) báo giá, hoặc trả phí cho việc hỗ trợ thiết lập, đó là một mối quan hệ riêng biệt, và Drumandbytes OÜ (Estonia, chi tiết bên dưới) là bên kiểm soát những gì liên quan.

Những gì chúng tôi thu thập từ quý vị: họ tên và địa chỉ email, những gì quý vị cho chúng tôi biết về việc thiết lập của quý vị (hệ điều hành, quốc gia, nhà cung cấp thư), thời gian quý vị chọn, và thông tin thanh toán trên hóa đơn. Quý vị cần cung cấp những thông tin này để chúng tôi báo giá và thực hiện công việc.

| Gì | Vì sao | Trong bao lâu |
| --- | --- | --- |
| Họ tên, địa chỉ email và những gì quý vị đã viết cho chúng tôi | Để trả lời quý vị, báo giá và thực hiện công việc | Trong khi yêu cầu hoặc công việc còn đang mở; nếu quý vị không trở thành khách hàng thì sẽ bị xóa |
| Thư từ trao đổi với khách hàng | Để hỗ trợ quý vị và giải quyết mọi khiếu nại | Tối đa ba năm sau công việc, sau đó bị xóa |
| Thông tin thanh toán trên hóa đơn | Để lập hóa đơn cho quý vị và đáp ứng nghĩa vụ kế toán của chúng tôi | Bảy năm, theo yêu cầu của Luật Kế toán Estonia |

Các buổi thiết lập trực tiếp không được ghi lại. Trong một buổi, chúng tôi có thể thấy màn hình của quý vị, nơi có thể hiển thị hồ sơ hoặc phản hồi từ nhà môi giới của quý vị, nhưng chúng tôi không giữ lại gì. Quý vị nhập mật khẩu hộp thư trên máy tính của chính mình; chúng tôi không bao giờ nhận, ghi lại nó hay giữ bất kỳ quyền truy cập nào vào máy của quý vị sau đó.

Ai khác xử lý dữ liệu: Chúng tôi dùng một vài nhà cung cấp để vận hành việc này, và họ hành động theo chỉ dẫn của chúng tôi:

| Ai | Họ xử lý gì | Vì sao |
| --- | --- | --- |
| Stripe | Thông tin thanh toán và hóa đơn của quý vị | Nhận thanh toán, biên lai và mọi khoản thuế |
| Nhà cung cấp email của chúng tôi | Thư của quý vị gửi đến và nhận từ chúng tôi | Trả lời quý vị |

Một số nhà cung cấp này có thể xử lý dữ liệu bên ngoài EEA. Khi họ làm vậy, họ dựa vào các biện pháp bảo vệ mà pháp luật công nhận, chẳng hạn quyết định về mức độ bảo vệ tương xứng hoặc các điều khoản hợp đồng tiêu chuẩn. Chúng tôi không bán thông tin của quý vị hay dùng nó cho tiếp thị, và chúng tôi không đưa ra quyết định tự động nào về quý vị.

[Điều khoản thiết lập có phí](/support/terms/) quy định phần còn lại.

## Cơ sở pháp lý

Phân tích tổng hợp, không cookie trên một trang web công khai: lợi ích chính đáng,
Điều 6(1)(f) GDPR. Việc biết xấp xỉ có bao nhiêu người tìm thấy dự án là tương xứng,
và nó không thể nhận diện bất kỳ ai.

Thiết lập và hỗ trợ có phí: thực hiện các bước quý vị yêu cầu trước khi ký hợp đồng và
thực hiện hợp đồng (Điều 6(1)(b)), và giữ hóa đơn vì pháp luật yêu cầu
(Điều 6(1)(c)).

## Quyền của quý vị

Chúng tôi không giữ dữ liệu cá nhân nào về quý vị từ trang web này; không có gì được lưu ngoài
các số liệu tổng hợp và những gì các bên xử lý nêu trên giữ trong nhật ký của riêng họ.
Vì vậy không có gì của quý vị để chúng tôi xuất hay xóa.

Nếu quý vị đã viết thư cho chúng tôi hoặc từng là khách hàng, quý vị có thể hỏi chúng tôi đang giữ gì, yêu cầu
chỉnh sửa hoặc xóa, yêu cầu hạn chế cách chúng tôi sử dụng, nhận nó ở
định dạng dùng được, hoặc phản đối việc chúng tôi sử dụng. Việc xóa không áp dụng cho hóa đơn mà chúng tôi phải giữ
theo luật. Khi chúng tôi dựa vào sự đồng ý của quý vị, quý vị có thể rút lại bất cứ lúc nào. Hãy viết đến
<privacy@drumandbytes.com> và chúng tôi trả lời trong vòng một tháng.

Nếu quý vị dùng công cụ, dữ liệu nằm trên máy tính của quý vị, dưới sự kiểm soát của quý vị. Xóa
cơ sở dữ liệu là nó biến mất.

## Ai chịu trách nhiệm

Delistd được vận hành bởi Drumandbytes OÜ (mã đăng ký 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estonia. Hãy viết đến <privacy@drumandbytes.com> về bất cứ điều gì trên
trang này, kể cả bất kỳ quyền nào nêu trên.

Quý vị cũng có thể nêu bất cứ điều gì một cách công khai dưới dạng
[issue trên GitHub](https://github.com/drumandbytes/delistd/issues/new).

Nếu quý vị cho rằng chúng tôi làm sai, quý vị có thể khiếu nại lên Thanh tra Bảo vệ Dữ liệu Estonia
(Andmekaitse Inspektsioon, <https://www.aki.ee>) hoặc, nếu quý vị ở nơi khác trong EU hoặc EEA,
lên cơ quan bảo vệ dữ liệu quốc gia của quý vị; xem [Cơ quan bảo vệ quyền riêng tư](/vi/authorities/).
