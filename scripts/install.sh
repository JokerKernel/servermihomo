#!/bin/sh

set -eu

REPOSITORY="JokerKernel/servermihomo"
INSTALL_DIR="${SERVERMIHOMO_INSTALL_DIR:-/usr/local/sbin}"
BINARY_NAME="${SERVERMIHOMO_BINARY_NAME:-mihomo}"
RELEASE="${SERVERMIHOMO_VERSION:-latest}"
MODE="install"
TEMP_DIR=""
STAGED_FILE=""

COLOR_ENABLED=0
COLOR_MODE="$(printf '%s' "${SERVERMIHOMO_COLOR:-auto}" | sed 's/^[[:space:]]*//;s/[[:space:]]*$//' | tr '[:upper:]' '[:lower:]')"
case "$COLOR_MODE" in
	always|1|true|yes) COLOR_ENABLED=1 ;;
	never|0|false|no) ;;
	*)
		if [ -z "${NO_COLOR+x}" ] && [ "${TERM:-}" != "dumb" ]; then
			if [ -t 1 ] || { [ -n "${CLICOLOR_FORCE:-}" ] && [ "${CLICOLOR_FORCE}" != "0" ]; }; then
				COLOR_ENABLED=1
			fi
		fi
		;;
esac

if [ "$COLOR_ENABLED" -eq 1 ]; then
	COLOR_RESET='\033[0m'
	COLOR_ORANGE='\033[38;5;208m'
	COLOR_BOLD_ORANGE='\033[1;38;5;208m'
	COLOR_BLUE='\033[34m'
	COLOR_GREEN='\033[32m'
	COLOR_YELLOW='\033[33m'
	COLOR_RED='\033[31m'
else
	COLOR_RESET=''
	COLOR_ORANGE=''
	COLOR_BOLD_ORANGE=''
	COLOR_BLUE=''
	COLOR_GREEN=''
	COLOR_YELLOW=''
	COLOR_RED=''
fi

ui_title() {
	printf '%b%s%b\n' "$COLOR_BOLD_ORANGE" '╭─ ServerMihomo' "$COLOR_RESET"
	printf '%b%s%b\n' "$COLOR_ORANGE" "│ $1" "$COLOR_RESET"
	printf '%b%s%b\n\n' "$COLOR_BOLD_ORANGE" '╰──────────────────────────────────────────────' "$COLOR_RESET"
}

info() {
	printf '%b%s%b %s\n' "$COLOR_BLUE" '[信息]' "$COLOR_RESET" "$*"
}

success() {
	printf '%b%s%b %s\n' "$COLOR_GREEN" '✓' "$COLOR_RESET" "$*"
}

warn() {
	printf '%b%s%b %s\n' "$COLOR_YELLOW" '[警告]' "$COLOR_RESET" "$*"
}

fail() {
	printf '%b%s%b %s\n' "$COLOR_RED" '[错误]' "$COLOR_RESET" "$*" >&2
	exit 1
}

usage() {
	cat <<'EOF'
用法：sudo sh scripts/install.sh [版本|uninstall]

不指定版本时安装或更新到最新版本；也可以指定发布标签，例如 v0.0.7。
使用 uninstall 只删除 ServerMihomo 管理程序本身，保留 mihomo 服务及数据。

可选环境变量：
  SERVERMIHOMO_VERSION       要安装的发布标签，默认为 latest
  SERVERMIHOMO_INSTALL_DIR   安装目录，默认为 /usr/local/sbin
  SERVERMIHOMO_BINARY_NAME   安装后的命令名，默认为 mihomo
EOF
}

cleanup() {
	if [ -n "$STAGED_FILE" ]; then
		rm -f "$STAGED_FILE"
	fi
	if [ -n "$TEMP_DIR" ]; then
		rm -rf "$TEMP_DIR"
	fi
}

trap cleanup 0
trap 'exit 1' HUP INT TERM

case "${1:-}" in
	-h|--help)
		usage
		exit 0
		;;
	uninstall|--uninstall) MODE="uninstall" ;;
	"") ;;
	*) RELEASE="$1" ;;
esac

case "$RELEASE" in
	*[!A-Za-z0-9._-]*) fail "版本号包含不支持的字符：$RELEASE" ;;
esac
case "$BINARY_NAME" in
	""|*/*) fail "命令名不能为空或包含路径分隔符" ;;
esac
case "$INSTALL_DIR" in
	/*) ;;
	*) fail "安装目录必须是绝对路径：$INSTALL_DIR" ;;
esac

TARGET="${INSTALL_DIR}/${BINARY_NAME}"
if [ "$MODE" = "uninstall" ]; then
	ui_title "卸载管理程序"
elif [ -e "$TARGET" ] || [ -L "$TARGET" ]; then
	ui_title "管理程序更新"
else
	ui_title "管理程序安装"
fi

if [ "$(id -u)" -ne 0 ]; then
	if [ "$MODE" = "uninstall" ]; then
		fail "卸载管理程序需要 root 权限，请使用 sudo mihomo uninstall"
	fi
	fail "安装需要 root 权限，请使用 sudo sh scripts/install.sh，或通过 curl ... | sudo sh 运行"
fi
[ "$(uname -s)" = "Linux" ] || fail "目前仅支持 Linux"

if [ "$MODE" = "uninstall" ]; then
	if [ ! -e "$TARGET" ] && [ ! -L "$TARGET" ]; then
		info "管理程序未安装，无需卸载：${TARGET}"
		exit 0
	fi
	warn "此操作只删除 ServerMihomo 管理程序本身"
	info "程序文件：${TARGET}"
	info "将保留 mihomo 内核、systemd 服务、订阅、配置和代理环境"
	printf '%b%s%b' "$COLOR_YELLOW" '确认删除管理程序？[Y/1=确认，Q/0=返回，回车=取消]： ' "$COLOR_RESET"
	IFS= read -r CONFIRM || CONFIRM=""
	case "$CONFIRM" in
		y|Y|[yY][eE][sS]|1) ;;
		*) info "已取消卸载管理程序"; exit 0 ;;
	esac
	rm -f "$TARGET"
	success "管理程序已卸载：${TARGET}"
	info "mihomo 服务及其数据均已保留"
	exit 0
fi

for REQUIRED_COMMAND in awk chmod install mktemp mv sed uname; do
	command -v "$REQUIRED_COMMAND" >/dev/null 2>&1 || fail "缺少必要命令：$REQUIRED_COMMAND"
done

case "$(uname -m)" in
	x86_64|amd64) ARCH="amd64" ;;
	aarch64|arm64) ARCH="arm64" ;;
	*) fail "不支持的处理器架构：$(uname -m)" ;;
esac

proxy_configured() {
	[ -n "${HTTPS_PROXY:-}${https_proxy:-}${HTTP_PROXY:-}${http_proxy:-}${ALL_PROXY:-}${all_proxy:-}" ]
}

if command -v curl >/dev/null 2>&1; then
	download() {
		curl --fail --location --silent --show-error --retry 3 --connect-timeout 15 --output "$2" "$1"
	}
	download_api() {
		if ! proxy_configured; then
			download "$1" "$2"
			return
		fi
		info "正在通过代理访问 GitHub API..."
		if download "$1" "$2"; then
			return
		fi
		warn "通过代理获取 GitHub API 失败，正在尝试直连..."
		rm -f "$2"
		curl --fail --location --silent --show-error --retry 3 --connect-timeout 15 --noproxy '*' --output "$2" "$1"
	}
	download_asset() {
		curl --fail --location --show-error --retry 3 --connect-timeout 15 --progress-bar --output "$2" "$1"
	}
elif command -v wget >/dev/null 2>&1; then
	download() {
		wget --quiet --tries=3 --timeout=15 --output-document="$2" "$1"
	}
	download_api() {
		if ! proxy_configured; then
			download "$1" "$2"
			return
		fi
		info "正在通过代理访问 GitHub API..."
		if download "$1" "$2"; then
			return
		fi
		warn "通过代理获取 GitHub API 失败，正在尝试直连..."
		rm -f "$2"
		wget --no-proxy --quiet --tries=3 --timeout=15 --output-document="$2" "$1"
	}
	download_asset() {
		wget --tries=3 --timeout=15 --output-document="$2" "$1"
	}
else
	fail "需要 curl 或 wget 才能下载安装包"
fi

if command -v sha256sum >/dev/null 2>&1; then
	file_sha256() {
		sha256sum "$1" | awk '{print $1}'
	}
elif command -v shasum >/dev/null 2>&1; then
	file_sha256() {
		shasum -a 256 "$1" | awk '{print $1}'
	}
else
	fail "需要 sha256sum 或 shasum 才能校验安装包"
fi

version_is_older() {
	awk -v candidate="$1" -v current="$2" '
		function normalize(version) {
			sub(/^[vV]/, "", version)
			sub(/[-+].*$/, "", version)
			return version
		}
		BEGIN {
			candidate = normalize(candidate)
			current = normalize(current)
			candidate_parts = split(candidate, candidate_values, ".")
			current_parts = split(current, current_values, ".")
			parts = candidate_parts > current_parts ? candidate_parts : current_parts
			for (part = 1; part <= parts; part++) {
				candidate_value = candidate_values[part] == "" ? 0 : candidate_values[part]
				current_value = current_values[part] == "" ? 0 : current_values[part]
				if (candidate_value !~ /^[0-9]+$/ || current_value !~ /^[0-9]+$/) {
					exit 1
				}
				if ((candidate_value + 0) < (current_value + 0)) {
					exit 0
				}
				if ((candidate_value + 0) > (current_value + 0)) {
					exit 1
				}
			}
			exit 1
	}'
}

TEMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/servermihomo-install.XXXXXX")"
if [ "$RELEASE" = "latest" ]; then
	RELEASE_METADATA="${TEMP_DIR}/release.json"
	info "正在查询最新版本..."
	download_api "https://api.github.com/repos/${REPOSITORY}/releases/latest" "$RELEASE_METADATA"
	RELEASE_VERSION="$(sed -n 's/^[[:space:]]*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' "$RELEASE_METADATA" | sed -n '1p')"
	[ -n "$RELEASE_VERSION" ] || fail "无法从 GitHub Release 信息中解析最新版本"
else
	RELEASE_VERSION="$RELEASE"
fi
case "$RELEASE_VERSION" in
	*[!A-Za-z0-9._-]*) fail "发布版本包含不支持的字符：$RELEASE_VERSION" ;;
esac

ASSET="snailproxy-linux-${ARCH}-${RELEASE_VERSION}"
CHECKSUM_NAME="checksums_${RELEASE_VERSION}.txt"
DOWNLOAD_BASE="https://github.com/${REPOSITORY}/releases/download/${RELEASE_VERSION}"
ASSET_FILE="${TEMP_DIR}/${ASSET}"
CHECKSUM_FILE="${TEMP_DIR}/${CHECKSUM_NAME}"

CURRENT_VERSION=""
CURRENT_RELEASE=""
if [ -x "$TARGET" ]; then
	CURRENT_VERSION="$("$TARGET" --version 2>/dev/null | sed -n '1p' || true)"
	CURRENT_RELEASE="$(printf '%s\n' "$CURRENT_VERSION" | awk '$1 == "snailproxy" { print $2; exit }')"
fi
if [ -e "$TARGET" ]; then
	info "当前版本：${CURRENT_VERSION:-未知}"
fi
if [ "$RELEASE" = "latest" ] && [ -n "$CURRENT_RELEASE" ] && version_is_older "$RELEASE_VERSION" "$CURRENT_RELEASE"; then
	warn "远端 latest (${RELEASE_VERSION}) 低于当前版本 (${CURRENT_RELEASE})，已阻止自动降级"
	info "如需明确降级，请指定版本运行：sudo sh scripts/install.sh ${RELEASE_VERSION}"
	exit 0
fi

# 先下载小体积校验文件，用于验证现有程序和待安装程序。
download "${DOWNLOAD_BASE}/${CHECKSUM_NAME}" "$CHECKSUM_FILE"
EXPECTED_SHA256="$(awk -v asset="$ASSET" '$2 == asset || $2 == "*" asset { print $1; exit }' "$CHECKSUM_FILE")"
[ -n "$EXPECTED_SHA256" ] || fail "${CHECKSUM_NAME} 中没有 ${ASSET} 的校验值"

if [ -e "$TARGET" ]; then
	if [ "$CURRENT_RELEASE" = "$RELEASE_VERSION" ]; then
		CURRENT_SHA256="$(file_sha256 "$TARGET")"
		if [ "$CURRENT_SHA256" = "$EXPECTED_SHA256" ]; then
			success "当前已是最新版本，文件校验通过，无需更新"
			exit 0
		fi
		warn "当前版本号相同，但文件校验失败，将重新下载修复"
	fi
	ACTION="更新"
else
	ACTION="安装"
fi

info "正在下载 ${ASSET}..."
download_asset "${DOWNLOAD_BASE}/${ASSET}" "$ASSET_FILE"

ACTUAL_SHA256="$(file_sha256 "$ASSET_FILE")"
[ "$ACTUAL_SHA256" = "$EXPECTED_SHA256" ] || fail "安装包 SHA-256 校验失败"
success "SHA-256 校验通过"

chmod 0755 "$ASSET_FILE"
DOWNLOADED_VERSION="$("$ASSET_FILE" --version 2>/dev/null | sed -n '1p' || true)"
DOWNLOADED_RELEASE="$(printf '%s\n' "$DOWNLOADED_VERSION" | awk '$1 == "snailproxy" { print $2; exit }')"
[ "$DOWNLOADED_RELEASE" = "$RELEASE_VERSION" ] || fail "下载文件的版本不匹配：期望 ${RELEASE_VERSION}，实际 ${DOWNLOADED_VERSION:-未知}"

install -d -m 0755 "$INSTALL_DIR"
STAGED_FILE="${INSTALL_DIR}/.${BINARY_NAME}.new.$$"
install -m 0755 "$ASSET_FILE" "$STAGED_FILE"
mv -f "$STAGED_FILE" "$TARGET"
STAGED_FILE=""

success "${ACTION}完成：${TARGET}"
info "当前版本：${DOWNLOADED_VERSION}"
info "运行命令：sudo ${BINARY_NAME}"
