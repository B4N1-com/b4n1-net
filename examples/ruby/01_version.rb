# b4n1-net example 1: ask the engine its version. No network.
require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new
version = client.version.strip
puts "version: #{version}"
raise "no version" if version.empty?
puts "OK"
