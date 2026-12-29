import com.b4n1.net.NetClient;
public final class HelpCheck {
    public static void main(String[] args) throws Exception {
        NetClient client = new NetClient();
        String h = client.help().trim();
        if (!h.contains("b4n1") && !h.contains("version")) throw new IllegalStateException("help missing expected content");
        System.out.println("help ok, length=" + h.length());
        System.out.println("OK");
    }
}
