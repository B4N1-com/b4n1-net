import com.b4n1.net.NetClient;
public final class DocsList {
    public static void main(String[] args) throws Exception {
        NetClient client = new NetClient();
        String d = client.docs("").trim();
        System.out.println(d.substring(0, Math.min(300, d.length())));
        if (d.isEmpty()) throw new IllegalStateException("empty docs");
        System.out.println("OK");
    }
}
