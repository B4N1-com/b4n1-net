# b4n1-net example 6: list docs sections. No network.
require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new
docs = client.docs.strip
puts docs[0, 300]
raise "empty docs" if docs.empty?
puts "OK"
