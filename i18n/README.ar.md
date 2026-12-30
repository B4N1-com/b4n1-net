<p align="center">
  <img src="../b4n1net_presentation.png" alt="B4N1 Net — Sovereign transport. Sealed frames. Zero trust." width="100%" />
</p>

<div align="center">

# 📦 b4n1-net

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

** النقل السيادي. إطارات UDP مختومة مع HMAC وAEAD وإقرارات الاستلام - نواة أصلية واحدة وسبعة SDK مغلفة. لا يوجد وسيط خارجي، لا يوجد اعتماد على السحابة، لا يوجد قياس عن بعد.**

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

> **📖 الدليل كاملاً — [b4n1-com.github.io/b4n1-net](https://b4n1-com.github.io/b4n1-net/)**

</div>

---

## 📦 التثبيت — 7 سجلات، 1 نواة

| التسجيل | لغة | طَرد | يأمر |
|----------|----------|---------|---------|
| **PyPI** | Python 3.8+ | `b4n1-net` | `pip install b4n1-net` |
| **npm** | Node.js | `b4n1-net` | `npm install b4n1-net` |
| **NuGet** | .NET / C# | `b4n1.net` | `dotnet add package b4n1.net` |
| **RubyGems** | Ruby | `b4n1-net` | `gem install b4n1-net` |
| **Packagist** | PHP 8.1+ | `b4n1/b4n1-net` | `composer require b4n1/b4n1-net` |
| **Go** | Go 1.21+ | `b4n1-net/sdks/go` | `go get github.com/B4N1-com/b4n1-net/sdks/go` |
| **Maven المركزية** | Java 11+ | `com.b4n1:b4n1-net` | `implementation 'com.b4n1:b4n1-net:0.4.16'` (0.4.16 معلق هناك) |

تستخدم جميع الحزم السبع ** نفس النواة الأصلية ** (مترجمة مسبقًا، لا حاجة إلى مترجم). إن حزم SDK عبارة عن أغلفة رفيعة تنتج الملف الثنائي الذي تم تنزيله من ملف GitHub الإصدار عند الاستخدام الأول والتحقق منه `SHA256SUMS`.

---

## 🚀 بداية سريعة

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

## ⚙️ التكوين

ال SDK يحل الثنائي الأصلي تلقائيًا. التجاوز باستخدام متغير البيئة:

```bash
export B4N1NET_BIN_PATH=/path/to/b4n1net-linux-amd64
```

---

## 🖥 دعم المنصة

| منصة | أبنية |
|----------|---------------|
| **Linux** | x86_64, الذراع64, x86 |
| **macOS** | x86_64, الذراع64 |
| **Windows** | x86_64, x86 |

---

## 📄 الترخيص

ترخيص مصدر الأعمال 1.1 - راجع [الترخيص](../LICENSE) و [EULA.رسالة قصيرة](../EULA.txt).

