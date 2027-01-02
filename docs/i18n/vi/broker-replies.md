<!-- description: Cách xử lý phản hồi của nhà môi giới dữ liệu đối với yêu cầu xóa của quý vị: xác nhận, kiểm tra danh tính, từ chối, và những gì Delistd phân loại tự động. -->

# Xử lý phản hồi của nhà môi giới

Việc cần làm khi một nhà môi giới dữ liệu trả lời một yêu cầu xóa. Hầu hết các phản hồi không cần thay đổi gì trong repo; những phản hồi cần thì là các sự kiện ở cấp nhà môi giới, được ghi vào `data/brokers.yaml`.

## Phản hồi đến với quý vị như thế nào

Phản hồi đến hộp thư mà quý vị đã dùng để gửi. `delistd monitor` kéo thư từ miền của nhà môi giới
qua IMAP, phân loại từng thư (`internal/inbox/classify.go`) và ghi các dòng
lịch sử và quy trình; `delistd pipeline` cho thấy những gì còn cần con người xử lý.
Tự đọc hộp thư là cùng một công việc nhưng không ghi vào cơ sở dữ liệu.

Trạng thái của từng yêu cầu (đã gửi, đã xác nhận nhận, đã xác nhận, quá hạn) nằm trong hộp thư của quý vị và
lịch sử SQLite; không nằm trong repo này. Chỉ các sự kiện về *bản thân nhà môi giới* mới được ghi vào
`data/brokers.yaml`. Xem [EU-NOTES.md](../EU-NOTES.md) để biết vì sao ở đây không có
tệp trạng thái xem xét.

**Người gửi chưa xác minh.** Tiêu đề `From` có thể bị giả mạo, nên một phản hồi đọc như thành công hoặc “không lưu giữ dữ liệu” chỉ được tin khi máy chủ nhận đã bảo chứng cho người gửi (`dmarc=pass`, hoặc `dkim=pass` cho tên miền của người gửi) hoặc phản hồi trích dẫn `Message-ID` của một email Delistd đã gửi cho nhà môi giới đó. Nếu không, nó bị giữ lại: được lưu với nhãn “Cần xem xét” và độ tin cậy bị giới hạn ở 0,5, không thay đổi trạng thái của yêu cầu; trang Quy trình hiển thị nó để quý vị đọc. Tiêu đề `Authentication-Results` chỉ được tin khi authserv-id của nó khớp với tên miền của máy chủ hộp thư, một nhà cung cấp đã biết hoặc `inbox.auth_server_id`, và DKIM phải được ký bởi tên miền của người gửi (`header.d`; `header.i` chỉ là phương án dự phòng; căn chỉnh lỏng). Thư không có tiêu đề đáng tin được tính là chưa xác minh, không phải giả mạo. “Đánh dấu đã xem xét” bỏ cờ và, với phản hồi thành công hoặc không có dữ liệu, áp dụng trạng thái đó; một phản hồi đã xem xét sẽ không bị gắn cờ lại bởi lần quét lại hay `monitor --reclassify`. Thông báo trả lại cũng được kiểm tra như vậy, và một thông báo trả lại trích dẫn `Message-ID` mà Delistd đã gửi cũng được tính là đã xác minh; mọi thông báo khác cho một địa chỉ nhà môi giới thật được báo là chưa xác minh và chỉ được xóa bằng `bounces clear --include-unverified`. Trang của thư trả lời và `delistd pipeline replies` cho biết vì sao người gửi chưa được xác minh.

**Tự đặt loại cho một phản hồi.** Khi bộ phân loại không xác định được ý nghĩa của một phản hồi (“We do not hold any personal data about you”, “The data related to the details you provided has been deleted”), hãy mở nó từ mục Cần xem xét và dùng “Tự đặt loại” trên trang xem xét: đã hoàn tất, không giữ dữ liệu, cần biểu mẫu, cần xác nhận hoặc bị từ chối. Loại này được lưu với độ tin cậy đầy đủ, các cờ được bỏ, lần quét lại hoặc `delistd monitor --reclassify` để nguyên nó, và yêu cầu gửi nhà môi giới mới nhất chuyển sang giai đoạn tương ứng, giống như khi phản hồi đến đã được phân loại như vậy (một phản hồi cũ hơn lần gửi mới nhất thì không đổi giai đoạn). CLI làm điều tương tự: `delistd pipeline replies --needs-review` để liệt kê và `delistd pipeline review <id> [--type t]` để xử lý một phản hồi.

**Thư nhắc.** Khi `options.followup` bật, một nhà môi giới hoàn toàn không phản hồi sau thời hạn sẽ nhận một thư nhắc (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) ở lần gửi kế tiếp; nó hiện trong lịch sử và báo cáo bằng chứng dưới tên mẫu thư đó. Bất kỳ phản hồi nào, kể cả thông báo trả lại hay phản hồi chưa được phân loại, sẽ khiến lần gửi kế tiếp trở lại là một yêu cầu thông thường, vì vậy hãy phân loại các phản hồi trước chu kỳ tiếp theo. Một nhà môi giới vẫn im lặng sau thư nhắc sẽ không bị hỏi lại cho đến `resend_after_days`; hãy soạn thư khiếu nại bằng `delistd complaint` thay vào đó.

**Thư tối giản.** Khi `options.minimal_details` bật, các thư chỉ chứa họ tên, email và quốc gia, nên hãy dự kiến sẽ có nhiều phản hồi dạng “chúng tôi cần thêm thông tin để tìm quý vị” hơn. Hãy trả lời những phản hồi đó bằng tay kèm thông tin bổ sung mà nhà môi giới yêu cầu; đó là sự đánh đổi có chủ ý, không phải lỗi của nhà môi giới.

**Phản hồi từ tên miền khác.** Một phản hồi được khớp với nhà môi giới theo tên miền của người gửi trước, rồi theo tên miền con của nó (`mg.mailer.intelius.com` cho `intelius.com`). Tên miền cha gần nhất đã được lập chỉ mục sẽ được chọn, và các nền tảng dùng chung như `hubspot.com` không sở hữu tên miền con nào.

Một nền tảng quyền riêng tư hoặc bàn hỗ trợ (OneTrust, Zendesk, Jira) trả lời từ tên miền riêng của mình được khớp qua `Message-ID` mà nó trích dẫn trong `In-Reply-To` hoặc `References`: nhà môi giới là bên có yêu cầu mang ID đó. ID được trích dẫn chỉ là cách tìm ra phản hồi, nên phản hồi thành công hoặc “không lưu giữ dữ liệu” từ người gửi như vậy vẫn cần kết quả `dmarc` hoặc `dkim` đạt, nếu không nó bị giữ lại để xem xét.

Khi không có gì ở trên khớp, `delistd monitor --unmatched` liệt kê thư gần đây trông như phản hồi (tên miền của một nền tảng quyền riêng tư hoặc chủ đề liên quan đến quyền riêng tư), và `delistd monitor --attach <message-id> --broker <id>` lưu một thư vào nhà môi giới mà quý vị chỉ định. Trên trang Quy trình, thao tác tương đương là Phản hồi chưa khớp, rồi “Lưu vào nhà môi giới này”. Quý vị đã đọc nó, nên nó được tính là đã bảo chứng, và `Message-ID` riêng của nó được giữ lại để phản hồi tiếp theo của nền tảng trong cùng chuỗi tự khớp. Không có gì được lưu cho đến khi quý vị gắn.

Vẫn không khớp: phản hồi từ tên miền khác không trích dẫn gì của chúng tôi (nhiều hệ thống phiếu hỗ trợ gửi xác nhận đầu tiên dưới dạng một chuỗi mới), và phản hồi cho một yêu cầu không có `Message-ID` được lưu, chẳng hạn yêu cầu được đánh dấu đã gửi bằng tay.

**Hồ sơ nào nhận phản hồi.** Khi nhiều hồ sơ dùng chung một hộp thư, một phản hồi được lưu vào hồ sơ có email mang `Message-ID` mà nó trích dẫn (`In-Reply-To` hoặc `References`). Phản hồi không trích dẫn gì sẽ đến hồ sơ đã gửi email cho nhà môi giới đó gần nhất.

**Giới hạn kết nối.** `monitor` cho mỗi hộp thư đến 30 giây để kết nối, 60 giây cho mỗi lệnh IMAP và tổng cộng 5 phút, để một máy chủ bị treo không thể làm kẹt lần quét.

Khi quý vị đã xử lý xong một phản hồi, hãy chuyển nó ra khỏi hộp thư đến (Thùng rác là được: có thể
khôi phục, và không có gì ở đây làm trống thùng rác).

## Phản hồi → hành động

Các phân loại khớp với `ResponseType` trong `internal/inbox/response.go`.

| Phản hồi nói | Loại | Hành động |
|---|---|---|
| Đã xóa xong / đã chặn / “chúng tôi không còn giữ dữ liệu của quý vị” | `success` | không có: lưu trữ thư |
| “Không có hồ sơ / không khớp với quý vị” từ một nhà môi giới thật | `no_data_held` (Không giữ dữ liệu) | không có: họ vẫn là nhà môi giới thật, một lần thu thập lại trong tương lai có thể liệt kê quý vị trở lại |
| “Chúng tôi không phải nhà môi giới dữ liệu” / “Chỉ B2B, không thuộc phạm vi” | `rejected` | kiểm tra chính sách quyền riêng tư của công ty. Nếu công ty không có dữ liệu về ai ngoài khách hàng của mình: xóa mục khỏi `data/brokers.yaml`, rồi kiểm tra ngưỡng số lượng (bên dưới). Nếu công ty chỉ giữ dữ liệu về mọi người trong vai trò công việc: đặt `b2b: true` và thêm ghi chú có ngày. Nếu một công ty B2B yêu cầu rút khỏi danh sách: xóa và ghi lại trong [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| “Chúng tôi sẽ không xử lý việc này qua email - hãy dùng biểu mẫu web / cổng của chúng tôi” | `form_required` | đặt `email: ""`, đặt/làm mới `opt_out_url` thành biểu mẫu họ nêu, thêm một dòng `notes:` có ghi ngày |
| “Chúng tôi chỉ giữ dữ liệu cho quốc gia X; hãy ngừng gửi yêu cầu từ nơi khác cho chúng tôi” | - | đặt `countries: [XX]` (mã ISO) và thêm một dòng `notes:` có ghi ngày; hoặc xóa mục đó nếu họ yêu cầu được gỡ |
| Không xử lý nếu không có giấy tờ tùy thân do chính phủ cấp | - | trước tiên hãy từ chối bằng `delistd pipeline refuse-id <id> --send` (yêu cầu theo GDPR và UK GDPR). Nếu họ vẫn đòi: đặt `category: requires-id`, thêm một dòng `notes:` có ghi ngày (người dùng loại trừ hàng loạt danh mục này) |
| Liên kết xác nhận / danh tính để nhấp vào | `confirmation_required` | nhấp vào nó (hoặc chạy `delistd confirm`): không thay đổi dữ liệu. `confirm` chỉ mở các liên kết `https` thuộc tên miền của chính nhà môi giới |
| “Chúng tôi chỉ giữ ID quảng cáo di động; hãy gửi MAID / IDFA / AAID của quý vị” | bất kỳ (một cờ, không phải một loại) | Được gắn cờ “Yêu cầu ID quảng cáo”. Trả lời bằng `delistd pipeline reply-adid <id> [--label phone] --send` hoặc ô “Trả lời bằng ID quảng cáo” trên trang xem xét. ID lấy từ `advertising_ids` của hồ sơ và chỉ được gửi một lần, tới địa chỉ riêng của nhà môi giới. Không bao giờ đưa nó vào mẫu thư yêu cầu hay `notes:`. Các phản hồi đã lưu trước đó nhận cờ này sau `delistd monitor --reclassify` |
| Thư bị trả lại / địa chỉ không còn hoạt động | `bounced` | `delistd bounces mark <id>`, hoặc đặt `email: ""` + ghi chú có ngày bằng tay. Đừng bao giờ xóa một nhà môi giới thật chỉ vì thư bị trả lại: `MarkEmailUnreachable` trong `internal/broker/broker.go` tồn tại để bản ghi được giữ lại cho một địa chỉ hoạt động sau này |
| Từ chối dựa trên một trường hợp miễn trừ luật định có thật (FCRA / GLBA / DPPA), ngõ cụt thực sự | `rejected` | đặt `email: ""`, thêm một dòng `notes:` có ghi ngày nêu căn cứ; giữ lại dòng đó (xem mục `goodhire`) |

Một phản hồi `no_data_held` không cần hành động, nhưng hãy kiểm tra nó trước: yêu cầu chỉ chuyển sang “Không giữ dữ liệu” khi phản hồi có độ tin cậy cao (ít nhất 0,7) và không bị gắn cờ để xem xét. Các dòng tiêu đề như “not found” hay “no record” tự chúng không được tính là từ chối; nội dung thư mới quyết định. Hãy dùng thao tác phân loại lại (`monitor --reclassify`) trên một phản hồi cũ hơn vẫn hiển thị `rejected` mà đọc lên là không có hồ sơ. Các phản hồi có điều kiện và yêu cầu xác minh danh tính vẫn cần xem xét.

Việc phân loại lại làm việc từ văn bản đã lưu, không lấy lại thư. Nó giải quyết yêu cầu hiện tại và các công việc đang chờ đã bị thay thế chỉ khi phản hồi mới nhất có độ tin cậy cao, và giữ lại các yêu cầu và nhiệm vụ mới hơn, công việc đã hoàn thành hoặc đã bỏ qua, tiến độ quy trình thủ công, các thư gốc và ghi chú nhiệm vụ.

“Xóa mục” so với “để trống email” là một quyết định cần cân nhắc: hãy xóa khi
công ty thực sự không phải nhà môi giới và không có gì để quay lại; để trống +
ghi chú khi họ là nhà môi giới mà quý vị chỉ không thể liên hệ qua email, hoặc một ngõ cụt đáng ghi nhớ.

## Chỉnh sửa `data/brokers.yaml`

- **Ghi chú có ngày**: `notes: '<tóm tắt> (YYYY-MM-DD): <chi tiết, trích dẫn phản hồi khi hữu ích>'`. Nối thêm vào ghi chú hiện có thay vì thay thế lịch sử của nó.
- **Commit**: nếu khả thi, mỗi commit chỉ chứa thay đổi của một mục, với phạm vi `fix(brokers):` hoặc `chore(brokers):`. Conventional Commits; release-please đọc chúng.
- **Các tệp được tạo**: `site/data/brokers.json` và `site/data/guides.json` được tạo bởi `delistd guides` và bị git bỏ qua; Hugo dựng các trang hướng dẫn từ chúng (`site/content/brokers/_content.gotmpl`). Đừng tạo lại chúng chỉ vì một chỉnh sửa dữ liệu.
- **Ngưỡng số lượng**: sau mỗi lần thêm/xóa, hãy chạy `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, trang web và trang thiết lập trên web đều nêu “1,400+”: hãy giữ số lượng thực tế bằng hoặc trên 1.400 hoặc sửa tất cả ([auditing.md](auditing.md#the-public-count-claim)). CI của `internal/broker` cũng thất bại khi dưới `MinSaneBrokerCount` (200).
