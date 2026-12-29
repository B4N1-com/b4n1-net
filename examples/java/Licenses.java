import com.b4n1.net.NetClient;
public final class Licenses {
    public static void main(String[] args) throws Exception {
        NetClient client = new NetClient();
        String l = client.licenses().trim();
        System.out.println(l.substring(0, Math.min(200, l.length())));
        if (l.isEmpty()) throw new IllegalStateException("empty licenses");
        System.out.println("OK");
    }
}
