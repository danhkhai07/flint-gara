# Flint Gara

Module cho gara sửa xe: **xe hôm nay, lịch xưởng, khách tự đặt lịch, phiếu sửa chữa, kho phụ tùng, lịch sử xe, nhắc bảo dưỡng, thu chi và hoa hồng thợ**.

Backend **Go**, giao diện **TypeScript** (React), chia theo nghiệp vụ (**Domain-Driven Design**), cài được như ứng dụng (**PWA**).

Demo: https://flint-gara.pages.dev

## Chạy

Cần Go 1.26 và Node 22 để build. Máy chủ của khách chỉ cần một file `bin/flint`, giao diện nằm sẵn bên trong.

```bash
make            # build giao diện và máy chủ, ra bin/flint
./bin/flint     # http://127.0.0.1:5240, cấu hình configs/gara
make test       # test Go, kiểm tra kiểu TypeScript
make demo       # bản demo tĩnh cho Cloudflare Pages, ra web/dist-demo
deploy/release.sh   # gói cài đặt cho máy chủ của khách, ra release/
```

Cài lên máy chủ của khách, đăng nhập lần đầu, HTTPS, sao lưu, nâng cấp: xem [docs/HUONG-DAN-CAI-DAT.md](docs/HUONG-DAN-CAI-DAT.md).

| Biến môi trường | Ý nghĩa |
| --- | --- |
| `HOST`, `PORT` | Địa chỉ và cổng (mặc định 127.0.0.1, 5240) |
| `FLINT_CONFIG` | File cấu hình của khách (mặc định `configs/gara/config.json`) |
| `FLINT_DB` | File SQLite (mặc định `flint.sqlite`). File của bản JavaScript trước đây mở được luôn, nhớ sao lưu trước |
| `FLINT_TRUST_PROXY=1` | Khi chạy sau Caddy, Nginx hoặc Cloudflare Tunnel |
| `FLINT_BASE` | Đặt trang ở một đường dẫn con, ví dụ `/kho` |
| `FLINT_COOKIE` | Tên cookie đăng nhập. Đặt khác nhau khi nhiều bản chạy chung một địa chỉ |
| `FLINT_BACKUPS`, `FLINT_BACKUP_KEEP` | Thư mục sao lưu và số bản giữ lại (mặc định 14). `off` để tắt |
| `FLINT_BACKUP_HOOK` | Chương trình nhận đường dẫn của mỗi bản sao lưu mới, để chép sang máy khác |
| `FLINT_BACKUP_DAILY=0` | Không tự sao lưu mỗi ngày, khi đã có lịch bên ngoài |
| `FLINT_DEMO=0` | Tắt dữ liệu mẫu |
| `FLINT_FRAME_ANCESTORS` | Các trang được nhúng ứng dụng trong iframe |

Lần đầu mở trang, nhập mã thiết lập mà máy chủ in ra để tạo tài khoản chủ. `flint help` liệt kê các lệnh sao lưu, khôi phục, đặt lại mật khẩu.

`GET /healthz` cho biết máy chủ và dữ liệu có sẵn sàng không.

## Khách mới

```bash
./bin/flint new configs/<khách> --name "Tên cửa hàng" --color "#0f766e"
FLINT_CONFIG=configs/<khách>/config.json ./bin/flint
```

Lệnh này tạo thư mục khách mới từ `configs/gara` và bỏ dữ liệu của bản mẫu. Sửa tiếp trong `config.json` (cách gọi, đơn vị, tiền tố số phiếu), đặt logo và biểu tượng ứng dụng (`icon-192.png`, `icon-512.png`, `icon-maskable-512.png`) trong `configs/<khách>/public/`. Cấu hình sai thì chương trình báo lỗi ngay lúc mở.

## Một chiếc xe đi qua phần mềm như thế nào

1. **Nhận xe.** Gõ vài số cuối của biển, số điện thoại hoặc tên khách. Xe cũ hiện sẵn lịch sử, việc lần trước khách chưa làm và hạng mục còn bảo hành.
2. **Báo giá.** Thêm phụ tùng, công việc hoặc gói làm sẵn. Phụ tùng đúng dòng xe xếp lên trước. Khách duyệt từng hạng mục, hạng mục bị bỏ được nhắc lại ở lần sau.
3. **Sửa.** Hạng mục đã duyệt giữ chỗ phụ tùng theo thứ tự phiếu. Thiếu hàng thì xe chuyển sang Chờ phụ tùng và mã đó vào trang Cần nhập. Xuất phụ tùng là lập phiếu xuất kho thật, trừ tồn và ghi giá vốn.
4. **Giao xe.** Thu một phần hoặc đủ, có mã QR chuyển khoản, hẹn lần bảo dưỡng sau theo ngày hoặc số km. Bảo hành từng hạng mục bắt đầu từ ngày giao.

## Khách tự đặt lịch

Gửi khách link `/dat-lich` (trang Lịch hẹn có sẵn nút chép link và mã QR). Khách chọn việc cần làm và giờ còn trống, không cần tài khoản, rồi nhận link riêng để xem, đổi giờ hoặc hủy. Lịch hẹn hiện ngay trong Lịch xưởng bằng ô gạch chéo và được tính vào mức đông vắng. Khi xe tới, một nút biến lịch hẹn thành phiếu sửa, tự thêm khách và xe nếu chưa có.

- Tắt hoặc bật, số ngày đặt trước, số xe nhận cùng lúc và ngày nghỉ nằm ở Cấu hình, mục Khách tự đặt lịch. Mặc định tắt cho khách mới (`booking.on` trong `config.json`).
- Khách chỉ thấy giờ nào còn trống, không thấy xe hay khách nào khác. Phần công khai dùng bộ đường dẫn riêng (`garage.PublicRoutes`), giới hạn số lần gửi theo địa chỉ mạng. Chạy sau proxy thì cần `FLINT_TRUST_PROXY=1` để đếm đúng từng khách.
- Thời gian làm ước theo giờ công của các dịch vụ cùng nhóm. Một giờ hết chỗ khi số xe đang sửa cộng số xe đã hẹn bằng số xe nhận cùng lúc.
- Phần mềm khác được báo qua webhook với sự kiện `booking.created` và `booking.changed`.
- Trên bản demo tĩnh, lịch đặt chỉ nằm trong trình duyệt của người đặt.

## Vai trò

Chủ gara, quản lý, cố vấn dịch vụ, thủ kho, thợ. Sửa quyền và thêm vai trò ở trang Tài khoản. Máy chủ kiểm tra mọi yêu cầu; giá vốn và lãi không được gửi về máy của người không có quyền xem. Việc vượt quyền, như giảm giá quá mức hoặc giao xe khi khách còn nợ, hỏi tài khoản quản lý để duyệt tại chỗ.

## Quy tắc nghiệp vụ

- Trang đầu là Xe hôm nay: xe trễ hẹn, chờ khách duyệt giá hoặc thiếu phụ tùng đứng trên cùng, mỗi dòng có một nút cho bước tiếp theo.
- Lịch xưởng (chủ và quản lý) xếp phiếu theo ngày và giờ. Giờ bắt đầu là giờ vào sửa đã chọn, không có thì lấy lúc xe thật sự vào sửa. Độ dài là tổng giờ công của các việc, phần quá giờ đóng cửa chuyển sang sáng hôm sau.
- Một xe chỉ có một phiếu đang mở.
- Không giao xe khi phụ tùng đã duyệt còn chưa xuất.
- Trả phụ tùng về kho nhận lại đúng giá vốn lúc xuất.
- Mức chạy mỗi ngày tính từ số km các lần vào xưởng, dùng để đoán ngày tới hạn bảo dưỡng.
- Hoa hồng thợ tính trên tiền công của xe đã giao.

## Cấu trúc

```
internal/kernel/            thứ mọi nghiệp vụ dùng chung: lỗi, số, chữ, mã
internal/platform/          hạ tầng: dữ liệu, đánh số, sự kiện, đường dẫn API, máy chủ web, cấu hình
internal/access/            Tài khoản, phân quyền, nhật ký
internal/garage/            Xe, phiếu sửa, lịch xưởng
internal/importing/         Nhập danh sách từ Excel
internal/inventory/         Kho: chứng từ, thẻ kho, giá vốn
internal/purchasing/        Nhà cung cấp và công nợ
internal/suite/             ghép các nghiệp vụ thành một ứng dụng; máy chủ, demo và test đều bắt đầu từ đây
cmd/flint, cmd/demo         máy chủ; và cùng chương trình đó chạy trong trình duyệt
web/src/domains/<tên>/      trang và api.ts của từng nghiệp vụ, trùng tên với bên Go
web/src/products/           menu, giao diện và các trang của sản phẩm
configs/<khách>/            cấu hình, dữ liệu mẫu, logo
```

Mỗi nghiệp vụ gồm `domain/` (quy tắc thuần Go, không biết tới database hay web), `app/` (việc người dùng làm được), `sqlite/` (lưu và đọc) và `module.go` (đường dẫn API, kiểu cho TypeScript).

Quy ước:

1. **Quy tắc nằm trong `domain`.** Tồn kho chỉ đổi qua `StockCard`, nên tồn và thẻ kho không thể lệch nhau.
2. **Nghiệp vụ chỉ ghi bảng của mình.** Cần nghiệp vụ khác phản ứng thì phát sự kiện: phiếu nhập hoàn thành, `purchasing` tự ghi khoản trả nhà cung cấp. Cần hỏi thì qua một interface trong `ports.go`. Báo cáo được đọc chéo bảng, không được ghi.
3. **Một yêu cầu là một transaction**, kể cả khi đi qua nhiều nghiệp vụ: hoặc xong hết, hoặc không có gì thay đổi.
4. **Kiểu dữ liệu viết một lần ở Go.** `make types` sinh `types.gen.ts`; đổi tên trường ở Go mà quên giao diện thì không build được.
5. **Đổi cấu trúc bảng** là thêm một bước vào cuối `Migrations`, không sửa bước cũ.
6. **Lỗi cho người dùng** dùng `kernel.Invalid(...)`; lỗi khác được ghi log và người dùng chỉ thấy câu chung.

## Demo không cần máy chủ

Demo nằm trên hosting tĩnh, nơi máy chủ Go không chạy được. `cmd/demo` biên dịch chính chương trình Go này sang WebAssembly, chạy trong trình duyệt trên SQLite; mỗi người xem có dữ liệu riêng trên máy họ. Nhờ vậy demo luôn đúng như bản bàn giao, không phải viết nghiệp vụ hai lần, và không mở thêm cổng nào ra internet. Tải lần đầu khoảng 2 MB sau khi nén.

## Chừa chỗ cho dự án lớn hơn

- Dữ liệu đứng sau interface `Store` và `Reports`: thêm bản PostgreSQL cạnh `sqlite/` là chạy được nhiều máy chủ, quy tắc nghiệp vụ không đổi. Đăng nhập, đánh số và phần báo cáo cũng cần bản PostgreSQL. Hiện chưa làm.
- Trợ lý AI có thể gọi đúng các hàm trong `app/` như người dùng, nên chịu cùng quy tắc. Hiện chưa làm.

## Giấy phép

Bảo lưu mọi quyền, xem [LICENSE](LICENSE).
