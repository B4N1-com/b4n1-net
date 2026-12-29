import com.b4n1.net.NetClient;
public final class DemoJson {
    public static void main(String[] args) throws Exception {
        NetClient client = new NetClient();
        String d = client.demo(true).trim();
        System.out.println(d.substring(0, Math.min(200, d.length())));
        if (d.isEmpty()) throw new IllegalStateException("empty demo json");
        System.out.println("OK");
    }
}
