# frozen_string_literal: true

# b4n1-net: ask the engine its version and run the offline demo. No network.

require_relative "../../sdks/ruby/lib/b4n1net"

client = B4n1Net::Client.new

version = client.version.strip
raise "the engine did not report a version" if version.empty?

demo = client.demo.strip
raise "the offline demo returned nothing" if demo.empty?

puts "b4n1-net SDK #{B4n1Net::SDK_VERSION} engine #{version.split(/\s+/).last}"
