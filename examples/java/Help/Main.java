import com.b4n1.net.NetClient;
public final class Main {
    public static void main(String[] args) throws Exception {
        NetClient client = new NetClient();
        String h = client.help().trim();
        System.out.println(h.substring(0, Math.min(300, h.length())));
        if (h.isEmpty()) throw new IllegalStateException("empty help");
        System.out.println("OK");
    }
}
