package testdata.java.field_access;

public class Config {
    private String host = "localhost";
    private int port = 8080;
    
    public String getHost() {
        return this.host;
    }

    public int getPort() {
        return this.port;
    }

    public void setHost(String host) {
        this.host = host;
    }

    public void setPort(int port) {
        this.port = port;
    }

    public void configure(String host, int port) {
        this.host = host;
        this.port = port;
    }
}
