package com.ayush0624.airplaytv.receiver;

import java.util.Arrays;

public final class ReceiverEndpointTest {
    public static void main(String[] args) {
        // Existing installations should keep the same identity after an upgrade.
        byte[] address = ReceiverEndpoint.address(0x0605040302ffL);
        check(Arrays.equals(address, new byte[]{(byte) 0xfe, 2, 3, 4, 5, 6}), "stored address format");
        for (int low = 0; low < 256; low++) {
            check((ReceiverEndpoint.address(low)[0] & 3) == 2, "locally administered unicast");
        }

        int[] next = {7000};
        int bound = ReceiverEndpoint.listen(port -> {
            check(port == next[0]++, "try ports in order without probing twice");
            if (port == 7000) return -1;
            if (port == 7001) return 0;
            return 7012;
        });
        check(bound == 7012 && next[0] == 7003, "advertise the actual bound port and stop at success");

        next[0] = 7000;
        int failed = ReceiverEndpoint.listen(port -> {
            check(port == next[0]++ && port <= 7009, "stay within the advertised range");
            return 0;
        });
        check(failed < 0 && next[0] == 7010, "exhausted ports must not advertise a service");
    }

    private static void check(boolean condition, String message) {
        if (!condition) throw new AssertionError(message);
    }
}
