<!-- description: Điều mà việc đánh số phiên bản ngữ nghĩa của Delistd cam kết: cấu hình, CLI, dữ liệu và các định dạng không bị phá vỡ trong cùng một phiên bản chính. -->

# Tính ổn định và phiên bản

Delistd tuân theo [semantic versioning](https://semver.org/). Một thay đổi có thể làm hỏng một thiết lập đang hoạt động cần một phiên bản chính mới; tính năng mới đến trong các phiên bản phụ, còn bản sửa lỗi và cập nhật danh sách nhà môi giới đến trong các phiên bản vá.

Trang này định nghĩa thế nào được tính là “một thiết lập đang hoạt động”.

## Ổn định: không bị phá vỡ trong cùng một phiên bản chính

- **`config.yaml`**: mọi khóa trong lược đồ ở [configuration.md](configuration.md#every-key) và [commands.md](commands.md#cấu-hình), gồm `social.*`, `inbox.account_replies` và `options.no_local_law`. Một cấu hình hoạt động trên 4.0 tiếp tục tải và hoạt động như cũ trên mọi bản 4.x. Các khóa mới là tùy chọn và mặc định giữ hành vi cũ; `inbox.auth_server_id` là một khóa bổ sung như vậy. Các định dạng cũ hơn vẫn tải được và được ghi lại theo dạng hiện tại ở lần lưu tiếp theo:
  - `email.provider` không còn được đọc; nó biến mất ở lần lưu tiếp theo
  - `smtp.use_tls` có thể được đặt tường minh
  - `options.english_copy` (danh sách tùy chọn, bổ sung): khi vắng mặt hoặc rỗng thì giữ các thư cũ, chỉ bằng văn bản địa phương
  - các khóa đã bị gỡ như `pipeline.auto_confirm` bị bỏ qua
- **Các lệnh và cờ CLI** hiển thị bởi `delistd --help` và `delistd <command> --help`:
  - Tên, đối số và ý nghĩa giữ nguyên.
  - Mã thoát: 0 nghĩa là thành công và khác 0 nghĩa là thất bại. Hai cờ dùng chúng một cách có chủ đích: `delistd update --check` thoát với mã 1 khi có bản cập nhật, và `audit-brokers --fail-on-dead` thoát với mã khác 0 khi một nhà môi giới không còn hoạt động. `fill` và `confirm` thoát với mã khác 0 khi mọi mục trong một lần chạy đều thất bại, và `delistd update` thoát với mã khác 0 khi từ chối một danh sách trong đó hơn 20% số mục đổi email, `opt_out_url`, tên miền website hoặc id (`--force` sẽ áp dụng nó).
  - Một cờ đã ngừng dùng vẫn hoạt động, kèm cảnh báo ngừng hỗ trợ, cho đến phiên bản chính tiếp theo. (`monitor --once` đã ngừng dùng ở 1.x và bị gỡ ở 2.0; `auto --once` là một cờ khác, hiện hành.)
- **`history.db`**: các bản nâng cấp tự động di chuyển dữ liệu ở lần chạy đầu tiên mà không cần bước thủ công. Các cột chỉ được thêm vào; `broker_responses.reviewed`, `broker_responses.unverified` và `removal_requests.minimal` (0 cho các dòng có từ trước khi nó tồn tại) là những bổ sung như vậy. Hạ cấp xuống phiên bản cũ hơn sau khi nâng cấp không được hỗ trợ.
- **Định dạng `brokers.yaml`** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes`, và `countries`, `language` cùng `search_url` tùy chọn): `delistd update` trên mọi bản 3.x tải danh sách hiện tại từ `main`, nên định dạng chỉ có thể được thêm các trường tùy chọn. Một `id` khớp với `[A-Za-z0-9][A-Za-z0-9._-]*` (các id đi kèm đều viết thường); tên tệp bản nháp và ảnh chụp màn hình của một id có chữ hoa là id viết thường cộng một mã băm ngắn. Các danh sách `options.broker_file` của riêng quý vị vẫn hợp lệ. `delistd update` chỉ cài đặt các bản phát hành danh sách đã ký; với `--url`, lệnh cũng chấp nhận một tệp `brokers.yaml` chưa ký do quý vị chọn.
- Tên trường của **`delistd export --format json`**: các trường có thể được thêm, không bao giờ bị đổi tên hay gỡ bỏ. Các công cụ xử lý báo cáo bằng chứng có thể dựa vào chúng. 1.3 đã thêm `pipeline_set_by` cùng phản hồi và giá trị quy trình `no_data_held`; mỗi yêu cầu mang `minimal` (thư có được gửi với `minimal_details` hay không; false cho các dòng cũ hơn); bên tiêu thụ nên bỏ qua các giá trị mà họ không biết.
- **`delistd mcp`**: tên, đối số và kết quả của các công cụ, cùng các lệnh con `approve`/`pending`. Có thể thêm công cụ mới, đối số tùy chọn và trường kết quả.

## Không được bảo đảm: có thể thay đổi ở bất kỳ bản phát hành nào

- Giao diện web: các trang, route, endpoint HTMX và bố cục của nó. Đó là giao diện cục bộ, không phải API.
- Đầu ra CLI dành cho người đọc: bảng, emoji và cách diễn đạt. Hãy dùng `export --format json` cho bất cứ thứ gì máy đọc.
- Cách diễn đạt của các thư yêu cầu xóa và thư khiếu nại cùng bản dịch của chúng, và văn bản đã dịch của giao diện web. Nó được cải thiện khi các phản hồi của nhà môi giới cho chúng tôi biết điều gì hiệu quả.
- Nội dung của các danh sách nhà môi giới, của `data/social.yaml` (danh sách kiểm tra xóa tài khoản), của `data/authorities.yaml` và của các cấu hình sẵn cho nhà cung cấp thư trong phần thiết lập. Cấu hình sẵn chỉ điền trước các trường, nên một cấu hình sẵn thay đổi không bao giờ làm thay đổi cấu hình đã lưu.
- Các lệnh ẩn, chẳng hạn `guides`, trình tạo trang của trang web dự án.
- Các gói Go dưới `internal/`. Delistd là một chương trình, không phải một thư viện.

## Đã loại bỏ trong 4.0

[upgrading-to-4.0.md](upgrading-to-4.0.md) liệt kê những gì 4.0 đã loại bỏ và những gì quý vị cần thay đổi.

## Việc đổi tên Eraser → Delistd

Dự án được đổi tên từ Eraser thành Delistd ở bản 2.3. Mọi tên cũ vẫn hoạt động suốt 2.x. Bản 3.0 đã gỡ lệnh `eraser`, các biến môi trường `ERASER_*` và thẻ image `ghcr.io/drumandbytes/eraser`; [upgrading-to-3.0.md](upgrading-to-3.0.md) liệt kê những gì cần thay đổi. Còn lại hai chuyển hướng: `eraser.drumandbytes.dev` đến `delistd.dev` (giữ nguyên đường dẫn) và cask Homebrew `eraser`, mà tap đã đổi tên thành `delistd`.

Đường dẫn module Go cũ `github.com/drumandbytes/eraser/cmd/eraser@latest` chưa bao giờ hoạt động với 2.x (Go bỏ qua các thẻ v2+ nếu không có hậu tố module `/v2`) và dưới đường dẫn cũ nó âm thầm cài v1.8.0. Hãy dùng `@main`, Homebrew, Docker hoặc tải bản phát hành. Không có chuyển hướng cho các đường dẫn module Go.

Những gì đã đổi tên và cách các thiết lập hiện có được chuyển tiếp nằm ở [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
