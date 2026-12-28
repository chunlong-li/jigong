#!/bin/bash
# 打包「记工」飞牛 fnOS 原生安装包（.fpk）
# 用法：bash scripts/build-fpk.sh [版本] [架构: amd64|arm64] [输出目录]
set -e
cd "$(dirname "$0")/.."

VER="${1:-$(cat VERSION 2>/dev/null | tr -d "\n")}"; [ -n "$VER" ] || VER=1.0.0
ARCH="${2:-amd64}"
OUT="${3:-/vol1/1000/安装包/jigong}"
ROOT="$(pwd)"
STAGE="$ROOT/.fpk-build"
PKG="$STAGE/pkg"

case "$ARCH" in
  amd64) GOARCH=amd64; PLATFORM=x86 ;;
  arm64) GOARCH=arm64; PLATFORM=arm ;;
  *) echo "架构只支持 amd64 / arm64"; exit 1 ;;
esac

echo "==> 1/5 构建前端"
( cd web && ( [ -d node_modules ] || npm ci --no-audit --no-fund >/dev/null ) && npm run build >/dev/null )

echo "==> 2/5 编译 $ARCH 二进制"
( cd server
  CGO_ENABLED=0 GOOS=linux GOARCH=$GOARCH GOPROXY=https://goproxy.cn,direct GOFLAGS=-mod=mod \
  go build -trimpath -ldflags "-s -w -X main.Version=$VER" -o "$STAGE/jigong" . )

echo "==> 3/5 组装运行目录（app/）"
rm -rf "$STAGE/app" && mkdir -p "$STAGE/app/ui/images"
cp "$STAGE/jigong" "$STAGE/app/jigong"; chmod 755 "$STAGE/app/jigong"
cp -r web/dist "$STAGE/app/web"
cat > "$STAGE/app/ui/config" <<'EOF'
{
  ".url": {
    "jigong.Application": {
      "title": "记工",
      "desc": "工地记工与结算（记工 / 进料 / 报价单 / 结算单）",
      "icon": "images/icon_{0}.png",
      "type": "iframe",
      "protocol": "http",
      "port": "${wizard_port}",
      "url": "/",
      "allUsers": true
    }
  }
}
EOF

echo "==> 4/5 生成图标"
python3 - "$STAGE/app/ui/images" "$STAGE" <<'PY'
import sys, os
from PIL import Image, ImageDraw

outdir = sys.argv[1]
rootdir = sys.argv[2]

def make(size):
    S = size * 4  # 4x 超采样
    img = Image.new('RGBA', (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    r = int(S * 0.22)
    # 圆角背景（深蓝渐变）
    for i in range(S):
        t = i / S
        col = (int(30 + 20 * t), int(70 + 40 * t), int(150 + 60 * t), 255)
        d.line([(0, i), (S, i)], fill=col)
    mask = Image.new('L', (S, S), 0)
    ImageDraw.Draw(mask).rounded_rectangle([0, 0, S - 1, S - 1], radius=r, fill=255)
    img.putalpha(mask)
    # 白色记录板
    bx0, by0, bx1, by1 = int(S * .24), int(S * .20), int(S * .76), int(S * .80)
    d.rounded_rectangle([bx0, by0, bx1, by1], radius=int(S * .06), fill=(255, 255, 255, 255))
    # 顶部夹子
    d.rounded_rectangle([int(S * .38), int(S * .15), int(S * .62), int(S * .25)],
                        radius=int(S * .04), fill=(255, 200, 90, 255))
    # 三条记录线
    for i, w in enumerate([0.62, 0.50, 0.56]):
        y = int(S * (.40 + i * .13))
        d.rounded_rectangle([int(S * .32), y, int(S * (.32 + w)), y + int(S * .055)],
                            radius=int(S * .03), fill=(46, 96, 180, 255))
    # 右下角对勾
    cx, cy = int(S * .66), int(S * .70)
    d.line([(cx - int(S * .07), cy), (cx - int(S * .02), cy + int(S * .06))],
           fill=(30, 160, 90, 255), width=int(S * .035))
    d.line([(cx - int(S * .02), cy + int(S * .06)), (cx + int(S * .07), cy - int(S * .06))],
           fill=(30, 160, 90, 255), width=int(S * .035))
    return img.resize((size, size), Image.LANCZOS)

os.makedirs(outdir, exist_ok=True)
for sz in (64, 256):
    make(sz).save(os.path.join(outdir, f'icon_{sz}.png'))
make(64).save(os.path.join(rootdir, 'ICON.PNG'))
make(256).save(os.path.join(rootdir, 'ICON_256.PNG'))
print('  icons ok')
PY

echo "==> 5/5 写入使用说明（README.txt）并打包"
RELEASE_NOTES=$(awk 'BEGIN{p=0} /^## v/{p=1} p{print} /^---$/{exit}' "$ROOT/server/internal/api/changelog.md" | head -40)
cat > "$STAGE/app/README.txt" <<EOF
记工 v$VER 使用说明

【安装步骤】
1. 在应用中心 → 手动安装，选择本 fpk 包；
2. 向导里填服务端口（默认 8910，可改）；
3. 安装完成后点桌面图标，或浏览器访问 http://<NAS地址>:<端口>；
4. 用默认账号登录，首次登录请到「设置」修改密码。

【功能说明】
数据说明：所有数据保存在应用数据目录 TRIM_PKGVAR/data（jigong.db），升级不会覆盖；卸载时可在向导里选择是否一并删除数据（默认保留），卸载/重装前建议自行备份整个 data 目录。纯本地存储，不上传任何数据。商店版已关闭在线更新，升级请到飞牛应用中心。
默认账号：admin / admin123（首次登录请修改密码）。
功能：工地项目、记工（一天/半天/加班、可修改）、进料登记、价格明细、报价单、结算单、材料清单；按尺寸算料（隔墙、吊顶、铝扣板、龙骨排料）、计算簿（自由算式+变量+模板+导出 Excel）；客户与工地联动、未结款统计；手机端适配。

【更新说明】
$RELEASE_NOTES
EOF

echo "==> 5/5 用 fnpack 打包并签名"
# fnpack 要求源码目录结构：app/ 下放运行文件，旁边是 manifest/cmd/config/wizard/图标
rm -rf "$PKG" && mkdir -p "$PKG" "$PKG/cmd" "$PKG/config" "$PKG/wizard"
mv "$STAGE/app" "$PKG/app"
cp "$STAGE/ICON.PNG" "$STAGE/ICON_256.PNG" "$PKG/"

cat > "$PKG/config/privilege" <<'EOF'
{
    "defaults":
    {
        "run-as": "package"
    }
}
EOF
echo '{}' > "$PKG/config/resource"

cat > "$PKG/cmd/main" <<'EOF'
#!/bin/bash
PID_FILE="${TRIM_PKGVAR}/app.pid"
DATA_DIR="${TRIM_PKGVAR}/data"
WEB_DIR="${TRIM_APPDEST}/web"
BIN="${TRIM_APPDEST}/jigong"
LOG="${TRIM_PKGVAR}/info.log"
PORT=8910
if [ -r "${TRIM_PKGETC}/config.env" ]; then
  . "${TRIM_PKGETC}/config.env"
  [ -n "${wizard_port:-}" ] && PORT="$wizard_port"
fi
check_process() { kill -0 "$1" 2>/dev/null; }
status() { [ -f "${PID_FILE}" ] && check_process "$(cat "${PID_FILE}")"; }
start_process() {
  status && return 0
  mkdir -p "${DATA_DIR}"
  echo "$(date '+%F %T') start on ${PORT}" >> "${LOG}"
  JIGONG_DISABLE_UPDATE=1 nohup "${BIN}" -port "${PORT}" -data-dir "${DATA_DIR}" -web-dir "${WEB_DIR}" >> "${LOG}" 2>&1 &
  echo $! > "${PID_FILE}"
}
stop_process() {
  [ -r "${PID_FILE}" ] || return 0
  pid=$(cat "${PID_FILE}")
  check_process "$pid" && kill -TERM "$pid"
  for i in $(seq 1 10); do check_process "$pid" || break; sleep 1; done
  check_process "$pid" && kill -KILL "$pid" 2>/dev/null
  rm -f "${PID_FILE}"
}
case "$1" in
  start) start_process ;;
  stop) stop_process ;;
  status) if status; then exit 0; else exit 3; fi ;;
  *) exit 1 ;;
esac
EOF
chmod 755 "$PKG/cmd/main"

cat > "$PKG/cmd/install_init" <<'EOF'
#!/bin/bash
mkdir -p "${TRIM_PKGETC}" "${TRIM_PKGVAR}/data"
CONF="${TRIM_PKGETC}/config.env"
[ -f "$CONF" ] || { echo 'wizard_port=8910' > "$CONF"; chmod 644 "$CONF"; }
exit 0
EOF
chmod 755 "$PKG/cmd/install_init"

cat > "$PKG/cmd/config_callback" <<'EOF'
#!/bin/bash
set -e
PORT="${wizard_port:-}"
case "$PORT" in
  ''|*[!0-9]*) echo "端口必须是数字" > "${TRIM_TEMP_LOGFILE:-/dev/stderr}"; exit 1 ;;
esac
if [ "$PORT" -lt 1024 ] || [ "$PORT" -gt 65535 ]; then
  echo "端口必须是 1024-65535" > "${TRIM_TEMP_LOGFILE:-/dev/stderr}"; exit 1
fi
mkdir -p "${TRIM_PKGETC}"
CONF="${TRIM_PKGETC}/config.env"
TMP="${CONF}.new"
: > "$TMP"
if [ -r "$CONF" ]; then
  grep -v '^wizard_port=' "$CONF" >> "$TMP" || true
fi
printf 'wizard_port=%s\n' "$PORT" >> "$TMP"
mv "$TMP" "$CONF"
chmod 644 "$CONF"
"$(dirname "$0")/main" stop >/dev/null 2>&1 || true
sleep 1
"$(dirname "$0")/main" start
exit $?
EOF
chmod 755 "$PKG/cmd/config_callback"

for f in upgrade_init upgrade_callback config_init; do
  printf '#!/bin/bash\nexit 0\n' > "$PKG/cmd/$f"; chmod 755 "$PKG/cmd/$f"
done

# 安装后：把向导里填的端口写进 config.env 并启动（重装时旧 config.env 不会覆盖新端口，必须在这里改）
cat > "$PKG/cmd/install_callback" <<'EOF'
#!/bin/bash
set -e
PORT="${wizard_port:-8910}"
case "$PORT" in ''|*[!0-9]*) PORT=8910;; esac
if [ "$PORT" -lt 1024 ] || [ "$PORT" -gt 65535 ]; then PORT=8910; fi
mkdir -p "${TRIM_PKGETC}"
CONF="${TRIM_PKGETC}/config.env"
TMP="${CONF}.new"
: > "$TMP"
if [ -r "$CONF" ]; then
  grep -v '^wizard_port=' "$CONF" >> "$TMP" || true
fi
printf 'wizard_port=%s\n' "$PORT" >> "$TMP"
mv "$TMP" "$CONF"
chmod 644 "$CONF"
"$(dirname "$0")/main" stop >/dev/null 2>&1 || true
sleep 1
"$(dirname "$0")/main" start
exit $?
EOF
chmod 755 "$PKG/cmd/install_callback"

cat > "$PKG/cmd/uninstall_init" <<'EOF'
#!/bin/bash
"$(dirname "$0")/main" stop >/dev/null 2>&1 || true
sleep 1
exit 0
EOF
chmod 755 "$PKG/cmd/uninstall_init"

# 卸载后：按用户选择是否清除数据（默认保留）
cat > "$PKG/cmd/uninstall_callback" <<'EOF'
#!/bin/bash
case "${wizard_clear_data:-false}" in
  true|TRUE|True|1|yes|YES|on)
    rm -rf "${TRIM_PKGVAR}/data" "${TRIM_PKGVAR}/app.pid" "${TRIM_PKGVAR}/info.log" 2>/dev/null || true
    rm -f "${TRIM_PKGETC}/config.env" 2>/dev/null || true
    ;;
  *)
    # 保留数据：什么都不做，重装后继续用
    ;;
esac
exit 0
EOF
chmod 755 "$PKG/cmd/uninstall_callback"

cat > "$PKG/wizard/install" <<'EOF'
[
  {
    "stepTitle": "服务设置",
    "items": [
      {
        "type": "text",
        "field": "wizard_port",
        "label": "服务端口",
        "initValue": "8910",
        "placeholder": "1024-65535，默认 8910",
        "rules": [
          { "required": true, "message": "请填写服务端口" },
          { "pattern": "^(102[4-9]|10[3-9][0-9]|1[1-9][0-9]{2}|[2-9][0-9]{3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5])$", "message": "端口必须是 1024-65535" }
        ]
      }
    ]
  },
  {
    "stepTitle": "功能说明",
    "items": [
      { "type": "tips", "helpText": "数据说明：数据保存在应用数据目录 TRIM_PKGVAR/data（jigong.db），升级不覆盖；卸载时可选是否一并删除（默认保留），卸载前建议自行备份。" },
      { "type": "tips", "helpText": "功能：工地项目、记工（一天/半天/加班，可修改）、进料登记、价格明细、报价单、结算单、材料清单；按尺寸算料（隔墙、吊顶、铝扣板、龙骨排料）、计算簿（自由算式+变量+模板+导出 Excel）；客户与工地联动、未结款统计；手机端适配。" }
    ]
  }
]
EOF
cp "$PKG/wizard/install" "$PKG/wizard/config"

# 安装/升级向导里加「更新说明」一步（内容取 changelog 最新一段）
python3 - "$PKG" "$VER" <<'PY'
import json, pathlib, re, sys, html
pkg = pathlib.Path(sys.argv[1]); ver = sys.argv[2]
text = pathlib.Path('server/internal/api/changelog.md').read_text(encoding='utf-8')
m = re.search(r'## v[^\n]*\n(.*?)(?=\n## |\Z)', text, re.S)
body = m.group(1) if m else ''
lines = []
for raw in body.splitlines():
    t = raw.strip()
    if not t:
        continue
    if t.startswith('### '):
        lines.append('<b>' + html.escape(t[4:]) + '</b>')
    else:
        lines.append(html.escape(t))
help_text = '记工 v' + ver + '<br>' + '<br>'.join(lines)
if len(help_text) > 4000:
    help_text = help_text[:4000] + '…'

def add_step(path, step, prepend=False):
    p = pkg / 'wizard' / path
    data = json.loads(p.read_text(encoding='utf-8')) if p.exists() else []
    item = {'stepTitle': '更新说明', 'items': [{'type': 'tips', 'helpText': help_text}]}
    if prepend:
        data = [item] + data
    else:
        data = data + [item]
    p.write_text(json.dumps(data, ensure_ascii=False, indent=2), encoding='utf-8')

add_step('install', None)
add_step('upgrade', None, prepend=True)
PY
cat > "$PKG/wizard/uninstall" <<'EOF'
[
  {
    "stepTitle": "卸载选项",
    "items": [
      {
        "type": "switch",
        "field": "wizard_clear_data",
        "label": "同时删除记工的全部数据（数据库、配置）",
        "initValue": "false"
      },
      { "type": "tips", "helpText": "不勾选（默认）：数据保留在应用数据目录 <b>TRIM_PKGVAR/data</b>，重新安装后可以继续用。" },
      { "type": "tips", "helpText": "勾选：卸载时一并删除记工数据库和配置，<b>删了无法恢复</b>，请先自行备份。" }
    ]
  }
]
EOF

cat > "$PKG/manifest" <<EOF
appname               = jigong
version               = $VER
display_name          = 记工
desc                  = 工地记工与结算：记工（一天/半天/加班）、进料登记、价格明细、报价单与结算单（Excel 导出）。纯本地部署，数据只存在您自己的 NAS 上。默认账号 admin / admin123（首次登录请修改密码）。
platform              = $PLATFORM
source                = thirdparty
maintainer            = 东坑木作小李
maintainer_url        = https://github.com/chunlong-li/jigong
distributor           = 记工
distributor_url       = https://github.com/chunlong-li/jigong
service_port          = 8910
ctl_stop              = true
checkport             = false
desktop_uidir         = ui
desktop_applaunchname = jigong.Application
EOF

# 商店「应用介绍」(desc) 放上一版更新内容；商店「更新说明」(changelog) 放当前版本
python3 - "$PKG" <<'PYEOF'
import pathlib, re, sys, html
pkg = pathlib.Path(sys.argv[1])
text = pathlib.Path('server/internal/api/changelog.md').read_text(encoding='utf-8')

def html_of(body):
    lines = []
    for raw in body.splitlines():
        t = raw.strip()
        if not t:
            continue
        if t.startswith('### '):
            lines.append('<b>' + html.escape(t[4:]) + '</b>')
        else:
            lines.append(html.escape(t.lstrip('· ').strip()))
    out = '<br>'.join(lines)
    return out[:3000] + ('…' if len(out) > 3000 else '')

secs = re.findall(r'## (v[^\n]*)\n(.*?)(?=\n## |\Z)', text, re.S)
cur = html_of(secs[0][1]) if secs else ''
prev = html_of(secs[1][1]) if len(secs) > 1 else ''

mp = pkg / 'manifest'
s = mp.read_text(encoding='utf-8')
if cur and not re.search(r'^changelog\s*=', s, re.M):
    s = s.rstrip() + '\n' + 'changelog             = ' + cur + '\n'
if prev:
    def repl(m):
        val = m.group(0)
        if '<b>' in val:
            return val
        return val + '<br><b>上一版更新</b><br>' + prev
    s = re.sub(r'^desc\s*=.*$', repl, s, count=1, flags=re.M)
mp.write_text(s, encoding='utf-8')
PYEOF

mkdir -p "$OUT"
FPK="$OUT/jigong-v$VER-$ARCH-fnos.fpk"
if command -v fnpack >/dev/null 2>&1 && [ "$(fnpack cert status 2>/dev/null | grep -c ready)" -ge 1 ]; then
  ( cd "$PKG/.." && fnpack build -d "$PKG" 2>&1 | tail -6 )
else
  # CI 没有开发者证书：退回普通 tar 打包（不带签名）
  echo "==> 没有 fnpack 证书，改用 tar 打未签名 fpk"
  ( cd "$PKG" && tar -czf "$PKG/../jigong.fpk" . )
  echo "==> 提示：这是未签名包，仅用于发布 GitHub 附件；商店用的签名包在本机用开发者证书打"
fi

BUILT=$(ls -t "$PKG"/*.fpk "$PKG"/../*.fpk 2>/dev/null | head -1)
if [ -n "$BUILT" ]; then
  mv -f "$BUILT" "$FPK"
  if tar tzf "$FPK" 2>/dev/null | grep -q META-INF; then echo "==> 签名：已签"; else echo "==> 警告：未签名（无 META-INF）"; fi
  chmod 644 "$FPK"
  rm -rf "$STAGE"
  echo "==> 完成：$FPK"
  ls -lh "$FPK"
else
  echo "!! fnpack 没有产出 fpk"
  exit 1
fi
