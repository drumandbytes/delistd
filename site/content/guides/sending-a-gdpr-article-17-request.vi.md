---
title: "Gửi yêu cầu theo Điều 17 GDPR"
description: "Gửi yêu cầu xóa dữ liệu theo Điều 17 GDPR: nên viết gì, gửi cho ai, nhà môi giới phải phản hồi ra sao và những trường hợp miễn trừ mà họ có thể viện dẫn một cách hợp pháp."
---

Nếu bạn sống ở EU hoặc EEA, **Điều 17 GDPR** trao cho bạn quyền yêu cầu một công
ty xóa dữ liệu cá nhân mà họ đang nắm giữ về bạn. Các nhà môi giới dữ liệu là
“bên kiểm soát dữ liệu” theo GDPR và quyền này áp dụng trực tiếp với họ; việc bạn
chưa bao giờ đăng ký với họ hay công ty có trụ sở ngoài EU không thành vấn đề,
miễn là họ xử lý dữ liệu về người ở EU.

## Thế nào là “dữ liệu cá nhân của bạn”

Mọi thứ xác định được bạn hoặc có thể liên kết ngược về bạn: tên, địa chỉ (hiện
tại và trước đây), số điện thoại, địa chỉ email, ngày sinh, người thân và người
quen, hồ sơ việc làm và tài sản, cùng mọi hồ sơ hay điểm số mà nhà môi giới đã
xây dựng từ những dữ liệu đó. Bạn có quyền yêu cầu xóa **toàn bộ**, không chỉ các
trường hiển thị trên trang xem trước.

## Nên gửi gì

Một email ngắn là đủ. Email cần:

1. **Xác định bạn**: họ tên đầy đủ, email và (để họ tìm được hồ sơ) địa chỉ bưu
   chính, cùng mọi tên, email hoặc địa chỉ cũ mà nhà môi giới có thể đã dùng để
   lưu hồ sơ về bạn.
2. **Nêu yêu cầu**: rằng bạn đang thực hiện quyền được xóa theo **Điều 17 GDPR**
   và muốn xóa toàn bộ dữ liệu cá nhân liên quan đến bạn.
3. **Yêu cầu xác nhận bằng văn bản** khi việc xóa hoàn tất.
4. Tùy chọn, viện dẫn **Điều 19**: nhà môi giới cũng phải thông báo về việc xóa cho mọi bên mà họ đã bán hoặc chia sẻ dữ liệu của bạn (trừ khi điều đó là không thể hoặc đòi hỏi nỗ lực không tương xứng), và phải nêu tên những bên nhận đó nếu bạn yêu cầu.

Bạn không cần nêu lý do. “Dữ liệu không còn cần thiết cho mục đích mà nó được thu
thập” và “Tôi phản đối việc xử lý” (Điều 17(1)(a) và (c)) đều mặc định áp dụng với
một nhà môi giới.

Mẫu `gdpr` của Delistd bao quát tất cả những điều trên. Để tự gửi, hãy chạy
`delistd draft <broker-id>` (hoặc mở trang **Email** trong giao diện web) và dán
kết quả vào ứng dụng thư của bạn.

## Gửi cho ai

Địa chỉ về quyền riêng tư hoặc bảo vệ dữ liệu của nhà môi giới. [Danh bạ nhà môi
giới](/vi/brokers/) liệt kê địa chỉ mà Delistd đang lưu cho từng bên; nếu nhà môi
giới chỉ nhận yêu cầu qua biểu mẫu web hoặc một cổng riêng, thì liên kết đó được
hiển thị thay thế. Dùng biểu mẫu của họ cũng được; thời hạn pháp lý là như nhau.

## Xác minh danh tính

Nhà môi giới có thể yêu cầu bạn xác nhận danh tính trước khi xử lý (Điều 12(6)),
nhưng yêu cầu đó phải **tương xứng**. Xác nhận địa chỉ email mà họ đã có, hoặc đối
chiếu vài dữ liệu trong hồ sơ của bạn, là hợp lý. Bản sao đầy đủ hộ chiếu thường
thì không; nếu bạn có gửi giấy tờ tùy thân, hãy che ảnh, số giấy tờ và mọi trường
không cần thiết để đối chiếu với hồ sơ của bạn. Thời hạn một tháng chỉ tạm ngừng tính trong khoảng thời gian bạn thực sự cần để trả lời một yêu cầu xác minh tương xứng.

## Điều gì xảy ra tiếp theo

- Bên kiểm soát có **một tháng** kể từ khi nhận được để phản hồi. Thời hạn này có
  thể được gia hạn **thêm tối đa hai tháng** đối với các yêu cầu thực sự phức tạp
  hoặc có số lượng lớn, nhưng chỉ khi họ thông báo cho bạn về việc gia hạn *và lý
  do* trong tháng đầu tiên. Một yêu cầu xóa thông thường hiếm khi đủ phức tạp để
  biện minh cho điều này.
- Phản hồi nghĩa là một câu trả lời thực chất, “đã xong”, hoặc một lời từ chối có
  lý do, không phải một xác nhận tự động.
- Nếu họ từ chối, toàn bộ hoặc một phần, họ phải cho bạn biết **vì sao**, họ dựa
  vào trường hợp miễn trừ nào, và rằng bạn có thể khiếu nại lên cơ quan giám sát
  cũng như kiện ra tòa.
- Họ không được thu phí trừ khi yêu cầu “rõ ràng vô căn cứ hoặc quá mức”; một yêu
  cầu xóa đơn lẻ, bình thường không thuộc hai trường hợp đó.

## Các trường hợp miễn trừ mà nhà môi giới có thể viện dẫn hợp pháp

Điều 17(3) cho phép bên kiểm soát giữ lại dữ liệu *cụ thể* bất chấp yêu cầu của
bạn, khi dữ liệu đó vẫn còn cần thiết cho:

- việc thực hiện quyền tự do biểu đạt và thông tin;
- việc tuân thủ một nghĩa vụ pháp lý, hoặc một nhiệm vụ vì lợi ích công cộng;
- việc lưu trữ vì lợi ích công cộng, nghiên cứu khoa học hoặc lịch sử, hoặc thống
  kê;
- việc xác lập, thực hiện hoặc bảo vệ các yêu sách pháp lý.

Với một nhà môi giới dữ liệu, các trường hợp này hầu như không bao giờ bao gồm
chính hồ sơ tiếp thị hay hồ sơ tìm kiếm người. Nếu họ viện dẫn, hãy yêu cầu họ chỉ
rõ chính xác dữ liệu nào bị ảnh hưởng và xóa phần còn lại.

## “Chúng tôi không giữ dữ liệu nào về bạn”

Một số nhà môi giới, đặc biệt là các công ty adtech, lập hồ sơ theo cookie hoặc mã
định danh thiết bị thay vì theo tên của bạn, và có thể trả lời rằng họ không tìm
thấy bạn. Hãy yêu cầu họ xác nhận bằng văn bản rằng họ không giữ dữ liệu nào gắn
với tên, email hoặc địa chỉ bưu chính của bạn, và xóa mọi thứ khớp về sau. Câu trả
lời “không có dữ liệu” bằng văn bản đó tự nó cũng là bằng chứng hữu ích.

## Các quyền liên quan

- **Điều 15 (quyền truy cập)**: hỏi họ đang giữ dữ liệu gì và đã chia sẻ cho ai,
  trước hoặc cùng lúc với yêu cầu xóa.
- **Điều 21 (quyền phản đối)**: với việc xử lý cho tiếp thị trực tiếp, bạn có thể
  phản đối hoàn toàn, và bên kiểm soát phải dừng lại; không có trường hợp miễn
  trừ nào.

## Nếu họ phớt lờ bạn

Xem [Khi nhà môi giới phớt lờ bạn](/vi/guides/when-a-broker-ignores-you/).
