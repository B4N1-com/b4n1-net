# b4n1-net example 10: help check. No network.
require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new
help_text = client.help.strip
raise "no version in help" unless help_text.include?("version") || help_text.include?("b4n1")
puts "help ok, length=#{help_text.length}"
puts "OK"
