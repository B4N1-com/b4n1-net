import com.b4n1.net.NetClient;
public final class Version {
    public static void main(String[] args) throws Exception {
        NetClient client = new NetClient();
        String v = client.version().trim();
        System.out.println("version: " + v);
        if (v.isEmpty()) throw new IllegalStateException("no version");
        System.out.println("OK");
    }
}
