import com.b4n1.net.NetClient;
public final class StatusJson {
    public static void main(String[] args) throws Exception {
        NetClient client = new NetClient();
        String s = client.status(true).trim();
        System.out.println(s.substring(0, Math.min(200, s.length())));
        if (s.isEmpty()) throw new IllegalStateException("empty status json");
        System.out.println("OK");
    }
}
