import com.b4n1.net.NetClient;
public final class Demo {
    public static void main(String[] args) throws Exception {
        NetClient client = new NetClient();
        String d = client.demo(false).trim();
        System.out.println("demo length: " + d.length());
        if (d.isEmpty()) throw new IllegalStateException("empty demo");
        System.out.println("OK");
    }
}
