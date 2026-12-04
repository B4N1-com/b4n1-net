import com.b4n1.net.NetClient;

/** b4n1-net: ask the engine its version and run the offline demo. No network. */
public final class Example {
    public static void main(String[] args) throws Exception {
        NetClient client = new NetClient();

        String version = client.version().trim();
        if (version.isEmpty()) {
            throw new IllegalStateException("the engine did not report a version");
        }

        String demo = client.demo(false).trim();
        if (demo.isEmpty()) {
            throw new IllegalStateException("the offline demo returned nothing");
        }

        String[] words = version.split("\\s+");
        System.out.println("b4n1-net SDK " + NetClient.SDK_VERSION + " engine " + words[words.length - 1]);
    }
}
