<!-- description: Điều mà việc đánh số phiên bản ngữ nghĩa của Delistd cam kết: cấu hình, CLI, dữ liệu và các định dạng không bị phá vỡ trong cùng một phiên bản chính. -->

# Tính ổn định và phiên bản

Delistd tuân theo [semantic versioning](https://semver.org/). Một thay đổi có thể làm hỏng một thiết lập đang hoạt động cần một phiên bản chính mới; tính năng mới đến trong các phiên bản phụ, còn bản sửa lỗi và cập nhật danh sách nhà môi giới đến trong các phiên bản vá.

Trang này định nghĩa thế nào được tính là “một thiết lập đang hoạt động”.

## Ổn định: không bị phá vỡ trong cùng một phiên bản chính

- **`config.yaml`**: mọi khóa trong lược đồ ở [configuration.md](configuration.md#every-key) và [commands.md](commands.md#cấu-hình), gồm `social.*`, `inbox.account_replies` và `options.no_local_law`. Một cấu hình hoạt động trên 3.0 tiếp tục tải và hoạt động như cũ trên mọi bản 3.x. Các khóa mới là tùy chọn và mặc định giữ hành vi cũ; `inbox.auth_server_id` là một khóa bổ sung như vậy. Các định dạng cũ hơn vẫn tải được và được ghi lại theo dạng hiện tại ở lần lưu tiếp theo:
  - Các định dạng 1.x được di chuyển ở lần tải đầu tiên (bản gốc được giữ là `config.yaml.1x.bak`): khối `profile:` cấp cao nhất từ trước 0.11 trở thành `profiles: [{id: default}]`, và `country` ở dạng văn bản tự do trở thành mã ISO
  - `email.provider` không còn được đọc; nó biến mất ở lần lưu tiếp theo
  - `smtp.use_tls` có thể được đặt tường minh
  - `options.english_copy` (danh sách tùy chọn, bổ sung): khi vắng mặt hoặc rỗng thì giữ các thư cũ, chỉ bằng văn bản địa phương
  - các khóa đã bị gỡ như `pipeline.auto_confirm` bị bỏ qua
- **Các lệnh và cờ CLI** hiển thị bởi `delistd --help` và `delistd <command> --help`:
  - Tên, đối số và ý nghĩa giữ nguyên.
  - Mã thoát: 0 nghĩa là thành công và khác 0 nghĩa là thất bại. Hai cờ dùng chúng một cách có chủ đích: `delistd update --check` thoát với mã 1 khi có bản cập nhật, và `audit-brokers --fail-on-dead` thoát với mã khác 0 khi một nhà môi giới không còn hoạt động. `fill` và `confirm` thoát với mã khác 0 khi mọi mục trong một lần chạy đều thất bại, và `delistd update` thoát với mã khác 0 khi từ chối một danh sách trong đó hơn 20% số mục đổi email, `opt_out_url`, tên miền website hoặc id (`--force` sẽ áp dụng nó).
  - Một cờ đã ngừng dùng vẫn hoạt động, kèm cảnh báo ngừng hỗ trợ, cho đến phiên bản chính tiếp theo. (`monitor --once` đã ngừng dùng ở 1.x và bị gỡ ở 2.0; `auto --once` là một cờ khác, hiện hành.)
- **`history.db`**: các bản nâng cấp tự động di chuyển dữ liệu ở lần chạy đầu tiên mà không cần bước thủ công. Các cột chỉ được thêm vào; `broker_responses.reviewed`, `broker_responses.unverified` và `removal_requests.minimal` (0 cho các dòng có từ trước khi nó tồn tại) là những bổ sung như vậy. Hạ cấp xuống phiên bản cũ hơn sau khi nâng cấp không được hỗ trợ.
- **Định dạng `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes`, và `countries`, `language` cùng `search_url` tùy chọn): `delistd update` trên mọi bản 3.x tải danh sách hiện tại từ `main`, nên định dạng chỉ có thể được thêm các trường tùy chọn. Một `id` khớp với `[A-Za-z0-9][A-Za-z0-9._-]*` (các id đi kèm đều viết thường); tên tệp bản nháp và ảnh chụp màn hình của một id có chữ hoa là id viết thường cộng một mã băm ngắn. Các danh sách `options.broker_file` của riêng bạn vẫn hợp lệ.
- Tên trường của **`delistd export --format json`**: các trường có thể được thêm, không bao giờ bị đổi tên hay gỡ bỏ. Các công cụ xử lý báo cáo bằng chứng có thể dựa vào chúng. 1.3 đã thêm `pipeline_set_by` cùng phản hồi và giá trị quy trình `no_data_held`; mỗi yêu cầu mang `minimal` (thư có được gửi với `minimal_details` hay không; false cho các dòng cũ hơn); bên tiêu thụ nên bỏ qua các giá trị mà họ không biết.

## Không được bảo đảm: có thể thay đổi ở bất kỳ bản phát hành nào

- Giao diện web: các trang, route, endpoint HTMX và bố cục của nó. Đó là giao diện cục bộ, không phải API.
- Đầu ra CLI dành cho người đọc: bảng, emoji và cách diễn đạt. Hãy dùng `export --format json` cho bất cứ thứ gì máy đọc.
- Cách diễn đạt của các thư yêu cầu xóa và thư khiếu nại cùng bản dịch của chúng, và văn bản đã dịch của giao diện web. Nó được cải thiện khi các phản hồi của nhà môi giới cho chúng tôi biết điều gì hiệu quả.
- `delistd mcp` (máy chủ MCP, tên công cụ và đối số của nó, cùng các lệnh con `approve`/`pending`). Nó đang ở giai đoạn thử nghiệm và nằm ngoài cam kết về tính ổn định cho đến khi được nâng cấp vào trang này.
- Nội dung của các danh sách nhà môi giới, của `data/social.yaml` (danh sách kiểm tra xóa tài khoản), của `data/authorities.yaml` và của các cấu hình sẵn cho nhà cung cấp thư trong phần thiết lập. Cấu hình sẵn chỉ điền trước các trường, nên một cấu hình sẵn thay đổi không bao giờ làm thay đổi cấu hình đã lưu.
- Các lệnh ẩn, chẳng hạn `guides`, trình tạo trang của trang web dự án.
- Các gói Go dưới `internal/`. Delistd là một chương trình, không phải một thư viện.

## Sẽ bị loại bỏ trong Delistd 4.0

Những mục này vẫn hoạt động trong 3.x. Delistd in một ghi chú về từng mục, và chỉ khi nó áp dụng cho thiết lập của bạn (trang Cài đặt cũng hiển thị mục thứ nhất và thứ ba). Một thiết lập đã cập nhật sẽ không thấy gì.

- **`global` đi cùng các khu vực khác** trong `options.regions` hoặc `--region`, chẳng hạn `[eu, global]`. Hiện nay `global` khiến danh sách khớp với mọi nhà môi giới. Trong 4.0 nó không còn làm vậy, nên `[eu, global]` hoạt động như `[eu]`. Chỉ riêng `[global]` thì chỉ chọn các nhà môi giới global. Hãy xóa `global` nếu ý của bạn chỉ là EU; các nhà môi giới global đã được bao gồm sẵn cho mọi tập khu vực, và một danh sách rỗng vẫn có nghĩa là tất cả mọi người.
- **Tệp cấu hình 1.x và tên Eraser cũ.** 4.0 ngừng chuyển đổi `config.yaml` của 1.x (mọi lần tải trong 3.x đã làm việc này và giữ lại `config.yaml.1x.bak`), ngừng đọc mật khẩu email được niêm phong dưới khóa cũ `eraser/config-secret/v1`, và ngừng phát hiện lịch hệ điều hành được cài đặt dưới tên Eraser. Một lần tải trong 3.x tự lưu lại mật khẩu như vậy dưới khóa hiện tại; nếu không thể (cấu hình chỉ đọc hoặc được bảo vệ bằng cụm mật khẩu), hãy nhập lại mật khẩu trong Cài đặt hoặc bằng `delistd init`. Hãy thay lịch cũ bằng `delistd schedule install`.
- **Thư mục dữ liệu `~/.eraser`.** 4.0 chỉ tìm trong `~/.delistd`. Nếu ghi chú cho biết dữ liệu của bạn nằm trong `~/.eraser`, hãy chạy `mv ~/.eraser ~/.delistd`.
- **Tên lệnh cũ.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. Các tên cũ vẫn hoạt động như trước cho đến khi 4.0 loại bỏ chúng; hãy đổi chúng trong các tập lệnh của bạn. `audit-brokers` và `validate-brokers` không bị loại bỏ: chúng chỉ không còn hiển thị trong `--help`.

## Việc đổi tên Eraser → Delistd

Dự án được đổi tên từ Eraser thành Delistd ở bản 2.3. Mọi tên cũ vẫn hoạt động suốt 2.x. Bản 3.0 đã gỡ lệnh `eraser`, các biến môi trường `ERASER_*` và thẻ image `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) liệt kê những gì cần thay đổi. Còn lại hai chuyển hướng: `eraser.drumandbytes.dev` đến `delistd.dev` (giữ nguyên đường dẫn) và cask Homebrew `eraser`, mà tap đã đổi tên thành `delistd`.

Đường dẫn module Go cũ `github.com/drumandbytes/eraser/cmd/eraser@latest` chưa bao giờ hoạt động với 2.x (Go bỏ qua các thẻ v2+ nếu không có hậu tố module `/v2`) và dưới đường dẫn cũ nó âm thầm cài v1.8.0. Hãy dùng `@main`, Homebrew, Docker hoặc tải bản phát hành. Không có chuyển hướng cho các đường dẫn module Go.

Những gì đã đổi tên và cách các thiết lập hiện có được chuyển tiếp nằm ở [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
