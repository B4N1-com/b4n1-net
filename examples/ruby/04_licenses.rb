# b4n1-net example 4: print licenses. No network.
require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new
lic = client.licenses.strip
puts lic[0, 200]
raise "empty licenses" if lic.empty?
puts "OK"
