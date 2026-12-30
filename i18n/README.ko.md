<p align="center">
  <img src="../b4n1net_presentation.png" alt="B4N1 Net — Sovereign transport. Sealed frames. Zero trust." width="100%" />
</p>

<div align="center">

# 📦 b4n1-net

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**주권 운송. HMAC, AEAD 및 승인이 포함된 봉인된 UDP 프레임 - 기본 코어 1개, 7개 SDK 래퍼. 타사 브로커, 클라우드 종속성, 원격 측정이 없습니다.**

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-net.svg)](https://pypi.org/project/b4n1-net/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-net.svg)](https://pypi.org/project/b4n1-net/)
[![Pepy downloads](https://img.shields.io/pepy/dt/b4n1-net.svg)](https://pepy.tech/project/b4n1-net)
[![npm](https://img.shields.io/npm/v/b4n1-net.svg)](https://www.npmjs.com/package/b4n1-net)
[![npm downloads](https://img.shields.io/npm/dm/b4n1-net.svg)](https://www.npmjs.com/package/b4n1-net)
[![NuGet](https://img.shields.io/nuget/v/b4n1.net.svg)](https://www.nuget.org/packages/b4n1.net)
[![NuGet downloads](https://img.shields.io/nuget/dt/b4n1.net.svg)](https://www.nuget.org/packages/b4n1.net)
[![RubyGems](https://img.shields.io/gem/v/b4n1-net.svg)](https://rubygems.org/gems/b4n1-net)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-net.svg)](https://packagist.org/packages/b4n1/b4n1-net)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-net/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-net/sdks/go)

> **📖 전체 매뉴얼 — [b4n1-com.github.io/b4n1-net](https://b4n1-com.github.io/b4n1-net/)**

</div>

---

## 📦 설치 — 레지스트리 7개, 코어 1개

| 기재 | 언어 | 패키지 | 명령 |
|----------|----------|---------|---------|
| **PyPI** | Python 3.8+ | `b4n1-net` | `pip install b4n1-net` |
| **npm** | Node.js | `b4n1-net` | `npm install b4n1-net` |
| **NuGet** | .NET / C# | `b4n1.net` | `dotnet add package b4n1.net` |
| **RubyGems** | Ruby | `b4n1-net` | `gem install b4n1-net` |
| **Packagist** | PHP 8.1+ | `b4n1/b4n1-net` | `composer require b4n1/b4n1-net` |
| **Go** | Go 1.21+ | `b4n1-net/sdks/go` | `go get github.com/B4N1-com/b4n1-net/sdks/go` |
| **Maven 본부** | Java 11세 이상 | `com.b4n1:b4n1-net` | `implementation 'com.b4n1:b4n1-net:0.4.16'` (0.4.16 보류 중) |

7개 패키지 모두 **동일한 기본 코어**를 사용합니다(사전 컴파일되어 컴파일러가 필요하지 않음). SDK는 SDK에서 다운로드한 바이너리를 생성하는 씬 래퍼입니다. GitHub 처음 사용할 때 릴리스되고 그에 대해 검증되었습니다. `SHA256SUMS`.

---

## 🚀 빠른 시작

```python
# Python
from b4n1net import B4n1Net
net = B4n1Net()
print(net.info())
```

```javascript
// Node.js
const { B4n1Net } = require('b4n1-net');
const net = new B4n1Net();
console.log(net.info());
```

```csharp
// .NET / C#
using B4n1Net;
var net = new B4n1NetClient();
Console.WriteLine(net.Info());
```

```ruby
# Ruby
require 'b4n1net'
net = B4n1Net.new
puts net.info
```

```php
// PHP
$net = new \B4n1Net\Client();
echo $net->info();
```

```go
// Go
import b4n1net "github.com/B4N1-com/b4n1-net/sdks/go"
net := b4n1net.New()
fmt.Println(net.Info())
```

---

## ⚙️ 구성

그만큼 SDK 네이티브 바이너리를 자동으로 확인합니다. 환경 변수로 재정의합니다.

```bash
export B4N1NET_BIN_PATH=/path/to/b4n1net-linux-amd64
```

---

## 🖥 플랫폼 지원

| 플랫폼 | 아키텍처 |
|----------|---------------|
| **Linux** | x86_64, arm64, x86 |
| **macOS** | x86_64, arm64 |
| **Windows** | x86_64, x86 |

---

## 📄 라이선스

비즈니스 소스 라이선스 1.1 - [LICENSE] 참조](../LICENSE) 그리고 [EULA.txt](../EULA.txt).

