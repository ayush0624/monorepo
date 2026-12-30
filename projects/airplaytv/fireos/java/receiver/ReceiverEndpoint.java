package com.ayush0624.airplaytv.receiver;

import java.util.function.IntUnaryOperator;

/** Stable discovery identity and TCP binding policy for one receiver. */
public final class ReceiverEndpoint {
    private ReceiverEndpoint() {}

    public static byte[] address(long id) {
        byte[] bytes = new byte[6];
        for (int i = 0; i < bytes.length; i++) bytes[i] = (byte) (id >>> (8 * i));
        bytes[0] = (byte) ((bytes[0] & 0xfc) | 2);
        return bytes;
    }

    // Other Fire TV services can own 7000. Bind directly to avoid a race between
    // probing and starting. A zero request would just select 7000 again in JNI.
    public static int listen(IntUnaryOperator bind) {
        for (int port = 7000; port <= 7009; port++) {
            int bound = bind.applyAsInt(port);
            if (bound > 0) return bound;
        }
        return -1;
    }
}
