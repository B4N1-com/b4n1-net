# b4n1-net example 9: status json. No network.
require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new
st = client.status(json: true).strip
puts st[0, 200]
raise "empty status json" if st.empty?
puts "OK"
