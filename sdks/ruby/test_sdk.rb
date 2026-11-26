# frozen_string_literal: true

# Smoke test del wrapper Ruby de b4n1-net: el módulo carga, declara una versión
# semver y, si hay motor para esta plataforma, el binario responde.
require_relative "lib/b4n1net"

unless B4n1Net::SDK_VERSION.match?(/\A\d+\.\d+\.\d+\z/)
  raise "SDK_VERSION no es semver: #{B4n1Net::SDK_VERSION}"
end
raise "falta B4n1Net::Client" unless B4n1Net.const_defined?(:Client)

binary = B4n1Net.binary
if binary.nil?
  puts "ok (sin motor empaquetado para esta plataforma)"
  exit 0
end

version = B4n1Net::Client.new(binary).version
raise "version no cita el motor: #{version}" unless version.match?(/b4n1 net/)

puts "ok #{version}"
