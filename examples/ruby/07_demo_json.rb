# b4n1-net example 7: demo as json. No network.
require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new
demo = client.demo(json: true).strip
puts demo[0, 200]
raise "empty demo json" if demo.empty?
puts "OK"
