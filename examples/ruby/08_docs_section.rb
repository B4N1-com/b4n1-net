# b4n1-net example 8: docs section. No network.
require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new
sec = client.docs(section: "quickstart").strip
puts sec[0, 200]
raise "empty section" if sec.empty?
puts "OK"
