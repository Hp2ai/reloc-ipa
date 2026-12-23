import SwiftUI
import RelocMobile

@main
struct RelocApp: App {
    var body: some Scene { WindowGroup { ContentView() } }
}

struct ContentView: View {
    @State private var running = false
    @State private var status = "未启动"
    var body: some View {
        VStack(spacing: 20) {
            Text("Reloc 定位改写").font(.title2).bold()
            Text(status).foregroundColor(.secondary)
            Button(running ? "停止" : "启动服务端") {
                if running {
                    RelocmobileStop()
                    running = false; status = "已停止"
                } else {
                    var err: NSError?
                    RelocmobileStart(&err)
                    if let err { status = "启动失败: \(err.localizedDescription)" }
                    else { running = true; status = "运行中：代理 8463 / 选点页 8464（本机局域网 IP）" }
                }
            }.buttonStyle(.borderedProminent)
            Text("启动后在 Loon 里把 5 个定位域名分流到本机 IP:8463，Safari 打开本机 IP:8464 选点。App 需保持前台，iOS 后台会挂起服务端。")
                .font(.footnote).foregroundColor(.secondary)
        }.padding()
    }
}
