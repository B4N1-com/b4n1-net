# b4n1-net example 5: status. No network.
require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new
st = client.status.strip
puts st[0, 200]
raise "empty status" if st.empty?
puts "OK"
