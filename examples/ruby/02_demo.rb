# b4n1-net example 2: run the offline demo. No network.
require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new
demo = client.demo.strip
puts "demo length: #{demo.length}"
raise "empty demo" if demo.empty?
puts "OK"
