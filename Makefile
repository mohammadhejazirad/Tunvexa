export GOTOOLCHAIN := go1.27.5
OUT ?= $(HOME)/.cache/tunvexa-dev
export TUNVEXA_TEST_CORE := $(abspath $(OUT))/tunvexa-core
export TUNVEXA_TEST_SERVER := $(abspath $(OUT))/lab-server

.PHONY: build check integration cross generate scan inventory
build:
	@umask 077 && mkdir -p "$(OUT)"
	sh tools/core/build.sh "$(TUNVEXA_TEST_CORE)"
	umask 077 && CGO_ENABLED=0 go build -trimpath -mod=readonly -buildvcs=false -ldflags="-s -w" -o "$(OUT)/tunvexa" ./cmd/tunvexa
	"$(OUT)/tunvexa" engines verify

generate:
	go generate ./internal/ui/wizard

check:
	go mod verify
	go mod tidy -diff
	cd tools/core && go mod verify && go vet -tags with_quic,with_utls ./...
	go tool tui check internal/ui/wizard/doctor.gsx
	test -z "$$(gofmt -l cmd internal packaging tools/core)"
	go vet ./...
	TUNVEXA_TEST_CORE= go test -race -cover ./...
	go test -parallel 4 -run '^$$' -fuzz FuzzParse -fuzztime=6s ./internal/profiles
	go test -parallel 4 -run '^$$' -fuzz FuzzControl -fuzztime=6s ./internal/engine
	go test -parallel 4 -run '^$$' -fuzz FuzzMigration -fuzztime=6s ./internal/migrate

integration: build
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	go test -race -count=1 -cover ./...
	python3 scripts/installation-test.py "$(OUT)/tunvexa"
	python3 scripts/pty-test.py "$(OUT)/tunvexa"
	python3 scripts/cli-test.py "$(OUT)/tunvexa"

cross:
	sh scripts/cross-build.sh "$(OUT)/cross"

scan: build helper
	GOBIN="$(abspath $(OUT))" go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
	PATH="$$(go env GOROOT)/bin:$$PATH" "$(abspath $(OUT))/govulncheck" ./...
	cd tools/core && PATH="$$(go env GOROOT)/bin:$$PATH" "$(abspath $(OUT))/govulncheck" -tags with_quic,with_utls ./...
	"$(OUT)/govulncheck" -mode=binary "$(TUNVEXA_TEST_CORE)"
	"$(OUT)/govulncheck" -mode=binary "$(OUT)/tunvexa-helper"

inventory: build
	python3 scripts/inventory.py "$(OUT)"

.PHONY: measure
measure: inventory
	python3 scripts/measure.py "$(OUT)"

.PHONY: audit
audit:
	@umask 077 && mkdir -p "$(OUT)"
	GOBIN="$(abspath $(OUT))" go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
	PATH="$$(go env GOROOT)/bin:$$PATH" "$(abspath $(OUT))/staticcheck" ./...
	cd tools/core && PATH="$$(go env GOROOT)/bin:$$PATH" "$(abspath $(OUT))/staticcheck" -tags with_quic,with_utls ./...
	GOBIN="$(abspath $(OUT))" go install github.com/zricethezav/gitleaks/v8@v8.30.1
	"$(OUT)/gitleaks" dir --redact --no-banner .

.PHONY: stress
stress: build
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	TUNVEXA_STRESS=1 go test -count=1 -timeout 4m -v -run '^TestSessionResources$$' ./internal/engine

.PHONY: matrix
matrix: build
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	python3 scripts/protocol-evidence.py "$(OUT)"

.PHONY: helper
helper:
	@umask 077 && mkdir -p "$(OUT)"
	umask 077 && CGO_ENABLED=0 go build -trimpath -mod=readonly -buildvcs=false -ldflags="-s -w" -o "$(OUT)/tunvexa-helper" ./cmd/tunvexa-helper

.PHONY: helper-inventory
helper-inventory: helper
	python3 scripts/inventory.py "$(OUT)" helper-linux-amd64

.PHONY: network
network: build helper
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	go test -c -o "$(OUT)/network.test" ./internal/network
	CGO_ENABLED=0 go test -c -o "$(OUT)/engine.test" ./internal/engine
	python3 scripts/network-test.py "$(OUT)"

.PHONY: network-race
network-race: build helper
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	go test -c -o "$(OUT)/network.test" ./internal/network
	go test -race -c -cover -coverpkg=./internal/tunnel -o "$(OUT)/engine.test" ./internal/engine
	python3 scripts/network-test.py "$(OUT)"

.PHONY: network-wg
network-wg: build helper
	test -n "$(WG)"
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	go test -c -o "$(OUT)/network.test" ./internal/network
	go test -c -o "$(OUT)/engine.test" ./internal/engine
	TVX_WG="$(WG)" python3 scripts/network-test.py "$(OUT)"

.PHONY: package
package: cross
	python3 scripts/package_payload_test.py
	GOBIN="$(abspath $(OUT))" go install github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.49.2
	python3 scripts/package.py "$(OUT)"
	cd "$(OUT)/packages" && sha256sum --check SHA256SUMS

.PHONY: soak
soak: build
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	unshare --map-current-user --keep-caps --net sh -eu -c 'ip link set lo up; exec setpriv --ambient-caps=-all --inh-caps=-all --no-new-privs env TVX_SAMPLE_SECONDS=86400 python3 -u scripts/cli-test.py "$$1"' soak "$(OUT)/tunvexa"

.PHONY: network-openvpn
network-openvpn: build helper
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	go test -c -o "$(OUT)/network.test" ./internal/network
	go test -c -o "$(OUT)/engine.test" ./internal/engine
	TVX_OVPN=1 python3 scripts/network-test.py "$(OUT)"

.PHONY: network-oc
network-oc:
	test -n "$(OC_LAB)"
	@umask 077 && mkdir -p "$(OUT)"
	CGO_ENABLED=0 go test -c -o "$(OUT)/oc.test" ./internal/engine
	python3 scripts/ocserv-vm.py "$(OUT)/oc.test" "$(OC_LAB)"

.PHONY: xray xray-scan
xray: build
	sh tools/xray/build.sh "$(abspath $(OUT))/tunvexa-xray"
	"$(OUT)/tunvexa" engines verify --engine xray
	python3 scripts/inventory.py "$(OUT)" xray-linux-amd64
	python3 scripts/installation-test.py "$(OUT)/tunvexa" --xray
	TUNVEXA_XRAY_LAB=1 go test -count=1 -race -v -run '^TestXHTTP$$' ./internal/engine

xray-scan: xray
	GOBIN="$(abspath $(OUT))" go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
	cd tools/xray && GOWORK=off CGO_ENABLED=0 PATH="$$(go env GOROOT)/bin:$$PATH" "$(abspath $(OUT))/govulncheck" github.com/xtls/xray-core/main
	"$(OUT)/govulncheck" -mode=binary "$(abspath $(OUT))/tunvexa-xray"

.PHONY: offline-xray
offline-xray: xray-scan
	python3 scripts/optional-xray.py "$(OUT)"
	cd "$(OUT)/optional-xray" && sha256sum --check SHA256SUMS

.PHONY: appimage
appimage: package
	test -n "$(APPIMAGE_RUNTIME)"
	python3 scripts/appimage.py "$(OUT)" "$(APPIMAGE_RUNTIME)"
	cd "$(OUT)/appimage" && sha256sum --check SHA256SUMS

.PHONY: rpm-test
rpm-test: package
	python3 scripts/rpm-test.py "$(OUT)"

.PHONY: msi
msi: package
	python3 scripts/msi.py "$(OUT)"
	cd "$(OUT)/msi" && sha256sum --check SHA256SUMS

.PHONY: network-vm
network-vm: build helper
	test -n "$(LAB_KERNEL)"
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	CGO_ENABLED=0 go test -c -o "$(OUT)/network.test" ./internal/network
	CGO_ENABLED=0 go test -c -o "$(OUT)/engine.test" ./internal/engine
	python3 scripts/network-vm.py "$(OUT)" "$(LAB_KERNEL)"

.PHONY: pacman-test alpine-test
pacman-test: package
	python3 scripts/linux-package-test.py "$(OUT)" pacman

alpine-test: package
	test -n "$(LAB_KERNEL)" && test -n "$(ALPINE_LAB)"
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	CGO_ENABLED=0 go test -c -o "$(OUT)/alpine-engine.test" ./internal/engine
	python3 scripts/linux-package-test.py "$(OUT)" alpine "$(ALPINE_LAB)" "$(LAB_KERNEL)"

.PHONY: systemd-vm
systemd-vm: build provision
	TVX_STOCK_PEER=1 sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)-systemd"
	test -n "$(LAB_KERNEL)"
	CGO_ENABLED=0 go test -c -o "$(OUT)/network.test" ./internal/network
	python3 scripts/systemd-vm.py "$(OUT)" "$(LAB_KERNEL)"

.PHONY: network-soak
network-soak: build
	sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	go test -c -o "$(OUT)/network.test" ./internal/network
	TVX_NETWORK_SECONDS=86400 python3 -u scripts/network-test.py "$(OUT)"

.PHONY: osv
osv: cross helper-inventory
	@set -eu; for target in linux-amd64 linux-arm64 windows-amd64 windows-arm64 darwin-amd64 darwin-arm64; do \
		python3 scripts/inventory.py "$(OUT)/cross/$$target" "$$target"; \
	done
	cmp docs/sbom.cdx.json "$(OUT)/cross/linux-amd64/sbom.cdx.json"
	cmp docs/sbom-helper.cdx.json "$(OUT)/helper-inventory/sbom.cdx.json"
	@umask 077 && mkdir -p "$(abspath $(OUT))/osv"
	GODEBUG=http2client=0 GOWORK=off GOBIN="$(abspath $(OUT))/osv" go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.7.1
	curl --retry 3 --retry-max-time 240 --proto '=https' --fail --show-error --silent --max-time 180 --max-filesize 67108864 \
		-o "$(abspath $(OUT))/osv/Go.zip" https://osv-vulnerabilities.storage.googleapis.com/Go/all.zip
	python3 scripts/osv-inventory.py "$(abspath $(OUT))/osv/osv-scanner" "$(abspath $(OUT))/osv/Go.zip" "$(abspath $(OUT))/cross/"*/sbom.cdx.json docs/sbom-xray.cdx.json docs/sbom-helper.cdx.json

.PHONY: trojan-stock trojan-repeat
TROJAN_RUNS ?= 350
trojan-stock: build
	TVX_STOCK_PEER=1 sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)-stock"
	TUNVEXA_TEST_SERVER="$(TUNVEXA_TEST_SERVER)-stock" python3 scripts/trojan-trials.py stock "$(TROJAN_RUNS)"

trojan-repeat: build
	TVX_STOCK_PEER=0 sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)"
	python3 scripts/trojan-trials.py lab "$(TROJAN_RUNS)"

.PHONY: trojan-network
trojan-network: TROJAN_RUNS = 50
trojan-network: build
	TVX_STOCK_PEER=1 sh tools/core/lab.sh "$(TUNVEXA_TEST_SERVER)-stock"
	TUNVEXA_TEST_SERVER="$(TUNVEXA_TEST_SERVER)-stock" python3 scripts/trojan_network.py "$(TROJAN_RUNS)"

.PHONY: provision
provision: helper
	umask 077 && CGO_ENABLED=0 go build -trimpath -mod=readonly -buildvcs=false -ldflags="-s -w" -o "$(OUT)/tunvexa-provision" ./cmd/tunvexa-provision
	install -m 0644 packaging/linux/systemd/tunvexa-sysusers.conf packaging/linux/systemd/tunvexa-network.socket packaging/linux/systemd/tunvexa-network@.service "$(OUT)/"
	TUNVEXA_CHECK_HELPER="$(abspath $(OUT))/tunvexa-helper" go test -count=1 ./cmd/tunvexa-provision
