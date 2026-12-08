<!-- description: Cách xử lý phản hồi của nhà môi giới dữ liệu đối với yêu cầu xóa của bạn: xác nhận, kiểm tra danh tính, từ chối, và những gì Delistd phân loại tự động. -->

# Xử lý phản hồi của nhà môi giới

Việc cần làm khi một nhà môi giới dữ liệu trả lời một yêu cầu xóa. Hầu hết các phản hồi không cần thay đổi gì trong repo; những phản hồi cần thì là các sự kiện ở cấp nhà môi giới, được ghi vào `data/brokers.yaml`.

## Phản hồi đến với bạn như thế nào

Phản hồi đến hộp thư mà bạn đã dùng để gửi. `delistd monitor` kéo thư từ miền của nhà môi giới
qua IMAP, phân loại từng thư (`internal/inbox/classify.go`) và ghi các dòng
lịch sử và quy trình; `delistd pipeline` cho thấy những gì còn cần con người xử lý.
Tự đọc hộp thư là cùng một công việc nhưng không ghi vào cơ sở dữ liệu.

Trạng thái của từng yêu cầu (đã gửi, đã xác nhận nhận, đã xác nhận, quá hạn) nằm trong hộp thư của bạn và
lịch sử SQLite; không nằm trong repo này. Chỉ các sự kiện về *bản thân nhà môi giới* mới được ghi vào
`data/brokers.yaml`. Xem [EU-NOTES.md](../EU-NOTES.md) để biết vì sao ở đây không có
tệp trạng thái xem xét.

**Người gửi chưa xác minh.** Tiêu đề `From` có thể bị giả mạo, nên một phản hồi đọc như thành công hoặc "không lưu giữ dữ liệu" chỉ được tin khi máy chủ nhận đã bảo chứng cho người gửi (`dmarc=pass`, hoặc `dkim=pass` cho tên miền của người gửi) hoặc phản hồi trích dẫn `Message-ID` của một email Delistd đã gửi cho nhà môi giới đó. Nếu không, nó được lưu, đánh dấu "needs review" với độ tin cậy bị giới hạn ở 0,5, và không đẩy giai đoạn quy trình tiến lên; trang Quy trình hiển thị nó để bạn đọc. Thư không có tiêu đề `Authentication-Results` được tính là chưa xác minh, không phải giả mạo. Thông báo trả lại cũng được kiểm tra như vậy: thông báo cho một địa chỉ nhà môi giới thật mà không có kết quả DMARC hoặc DKIM đạt sẽ được báo là chưa xác minh và không bao giờ tự động xóa.

**Hồ sơ nào nhận phản hồi.** Khi nhiều hồ sơ dùng chung một hộp thư, một phản hồi được lưu vào hồ sơ có email mang `Message-ID` mà nó trích dẫn (`In-Reply-To` hoặc `References`). Phản hồi không trích dẫn gì sẽ đến hồ sơ đã gửi email cho nhà môi giới đó gần nhất.

**Giới hạn kết nối.** `monitor` cho mỗi hộp thư đến 30 giây để kết nối, 60 giây cho mỗi lệnh IMAP và tổng cộng 5 phút, để một máy chủ bị treo không thể làm kẹt lần quét.

Khi bạn đã xử lý xong một phản hồi, hãy chuyển nó ra khỏi hộp thư đến (Thùng rác là được: có thể
khôi phục, và không có gì ở đây làm trống thùng rác).

## Phản hồi → hành động

Các phân loại khớp với `ResponseType` trong `internal/inbox/response.go`.

| Phản hồi nói | Loại | Hành động |
|---|---|---|
| Đã xóa xong / đã chặn / “chúng tôi không còn giữ dữ liệu của bạn” | `success` | không có: lưu trữ thư |
| “Không có hồ sơ / không khớp với bạn” từ một nhà môi giới thật | `no_data_held` (Không giữ dữ liệu) | không có: họ vẫn là nhà môi giới thật, một lần thu thập lại trong tương lai có thể liệt kê bạn trở lại |
| “Chúng tôi không phải nhà môi giới dữ liệu” / “Chỉ B2B, không thuộc phạm vi” | `rejected` | xóa mục khỏi `data/brokers.yaml`, rồi kiểm tra ngưỡng số lượng (bên dưới) |
| “Chúng tôi sẽ không xử lý việc này qua email - hãy dùng biểu mẫu web / cổng của chúng tôi” | `form_required` | đặt `email: ""`, đặt/làm mới `opt_out_url` thành biểu mẫu họ nêu, thêm một dòng `notes:` có ghi ngày |
| “Chúng tôi chỉ giữ dữ liệu cho quốc gia X; hãy ngừng gửi yêu cầu từ nơi khác cho chúng tôi” | - | đặt `countries: [XX]` (mã ISO) và thêm một dòng `notes:` có ghi ngày; hoặc xóa mục đó nếu họ yêu cầu được gỡ |
| Không xử lý nếu không có giấy tờ tùy thân do chính phủ cấp | - | đặt `category: requires-id`, thêm một dòng `notes:` có ghi ngày (người dùng loại trừ hàng loạt danh mục này) |
| Liên kết xác nhận / danh tính để nhấp vào | `confirmation_required` | nhấp vào nó (hoặc chạy `delistd confirm`): không thay đổi dữ liệu. `confirm` chỉ mở các liên kết `https` thuộc tên miền của chính nhà môi giới |
| Thư bị trả lại / địa chỉ không còn hoạt động | `bounced` | `delistd mark-bounced <id>`, hoặc đặt `email: ""` + ghi chú có ngày bằng tay. Đừng bao giờ xóa một nhà môi giới thật chỉ vì thư bị trả lại: `MarkEmailUnreachable` trong `internal/broker/broker.go` tồn tại để bản ghi được giữ lại cho một địa chỉ hoạt động sau này |
| Từ chối dựa trên một trường hợp miễn trừ luật định có thật (FCRA / GLBA / DPPA), ngõ cụt thực sự | `rejected` | đặt `email: ""`, thêm một dòng `notes:` có ghi ngày nêu căn cứ; giữ lại dòng đó (xem mục `goodhire`) |

Một phản hồi `no_data_held` không cần hành động, nhưng hãy kiểm tra nó trước: yêu cầu chỉ chuyển sang “Không giữ dữ liệu” khi phản hồi có độ tin cậy cao (ít nhất 0,7) và không bị gắn cờ để xem xét. Các dòng tiêu đề như “not found” hay “no record” tự chúng không được tính là từ chối; nội dung thư mới quyết định. Hãy dùng thao tác phân loại lại (`monitor --reclassify`) trên một phản hồi cũ hơn vẫn hiển thị `rejected` mà đọc lên là không có hồ sơ. Các phản hồi có điều kiện và yêu cầu xác minh danh tính vẫn cần xem xét.

Việc phân loại lại làm việc từ văn bản đã lưu, không lấy lại thư. Nó giải quyết yêu cầu hiện tại và các công việc đang chờ đã bị thay thế chỉ khi phản hồi mới nhất có độ tin cậy cao, và giữ lại các yêu cầu và nhiệm vụ mới hơn, công việc đã hoàn thành hoặc đã bỏ qua, tiến độ quy trình thủ công, các thư gốc và ghi chú nhiệm vụ.

“Xóa mục” so với “để trống email” là một quyết định cần cân nhắc: hãy xóa khi
công ty thực sự không phải nhà môi giới và không có gì để quay lại; để trống +
ghi chú khi họ là nhà môi giới mà bạn chỉ không thể liên hệ qua email, hoặc một ngõ cụt đáng ghi nhớ.

## Chỉnh sửa `data/brokers.yaml`

- **Ghi chú có ngày**: `notes: '<tóm tắt> (YYYY-MM-DD): <chi tiết, trích dẫn phản hồi khi hữu ích>'`. Nối thêm vào ghi chú hiện có thay vì thay thế lịch sử của nó.
- **Commit**: nếu khả thi, mỗi commit chỉ chứa thay đổi của một mục, với phạm vi `fix(brokers):` hoặc `chore(brokers):`. Conventional Commits; release-please đọc chúng.
- **Các tệp được tạo**: `site/data/brokers.json` và `site/data/guides.json` được tạo bởi `delistd guides` và bị git bỏ qua; Hugo dựng các trang hướng dẫn từ chúng (`site/content/brokers/_content.gotmpl`). Đừng tạo lại chúng chỉ vì một chỉnh sửa dữ liệu.
- **Ngưỡng số lượng**: sau mỗi lần thêm/xóa, hãy chạy `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, trang web và trang thiết lập trên web đều nêu “1,300+”: hãy giữ số lượng thực tế bằng hoặc trên 1.300 hoặc sửa tất cả ([auditing.md](auditing.md#the-public-count-claim)). CI của `internal/broker` cũng thất bại khi dưới `MinSaneBrokerCount` (200).
