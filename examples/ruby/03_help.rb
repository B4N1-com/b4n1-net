# b4n1-net example 3: print help. No network.
require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new
help_text = client.help.strip
puts help_text[0, 300]
raise "empty help" if help_text.empty?
puts "OK"
