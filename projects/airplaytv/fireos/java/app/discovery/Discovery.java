package com.ayush0624.airplaytv.discovery;

import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;
import android.net.wifi.WifiManager;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;

import java.util.Map;

/** Advertises both receiver services for the lifetime of the foreground session.
 * Start, close and listener notifications run on the main thread.
 */
public final class Discovery implements AutoCloseable {
    public interface Listener {
        void ready(String name);
        void failed(String reason);
    }

    private final NsdManager nsd;
    private final WifiManager wifi;
    private final Listener listener;
    private final Handler main = new Handler(Looper.getMainLooper());
    private WifiManager.MulticastLock multicast;
    private Registration airPlay;
    private Registration raop;

    public Discovery(NsdManager nsd, WifiManager wifi, Listener listener) {
        this.nsd = nsd;
        this.wifi = wifi;
        this.listener = listener;
    }

    public void start(String airPlayName, String raopName, int port,
            Map<String, String> airPlayTxt, Map<String, String> raopTxt) {
        close();
        try {
            multicast = wifi.createMulticastLock("AirPlayTV");
            multicast.acquire();
            airPlay = new Registration("_airplay._tcp");
            raop = new Registration("_raop._tcp");
            airPlay.register(airPlayName, port, airPlayTxt);
            raop.register(raopName, port, raopTxt);
        } catch (RuntimeException error) {
            Log.e("AirPlayTV", "Could not start local discovery", error);
            fail("Could not advertise on the local network");
        }
    }

    private void fail(String reason) {
        close();
        listener.failed(reason);
    }

    @Override
    public void close() {
        if (airPlay != null) airPlay.unregister();
        if (raop != null) raop.unregister();
        airPlay = null;
        raop = null;
        if (multicast != null && multicast.isHeld()) multicast.release();
        multicast = null;
    }

    private final class Registration implements NsdManager.RegistrationListener {
        private final String type;
        private String registeredName;

        Registration(String type) {
            this.type = type;
        }

        void register(String name, int port, Map<String, String> txt) {
            NsdServiceInfo service = new NsdServiceInfo();
            service.setServiceType(type);
            service.setServiceName(name);
            service.setPort(port);
            for (Map.Entry<String, String> entry : txt.entrySet()) {
                service.setAttribute(entry.getKey(), entry.getValue());
            }
            nsd.registerService(service, NsdManager.PROTOCOL_DNS_SD, this);
        }

        boolean current() {
            return this == airPlay || this == raop;
        }

        @Override
        public void onServiceRegistered(NsdServiceInfo service) {
            main.post(() -> {
                registeredName = service.getServiceName();
                // A registration may finish after close or after a replacement session starts.
                if (!current()) {
                    unregister();
                } else if (airPlay.registeredName != null && raop.registeredName != null) {
                    listener.ready(airPlay.registeredName);
                }
            });
        }

        @Override
        public void onRegistrationFailed(NsdServiceInfo service, int error) {
            main.post(() -> {
                if (current()) fail("Could not advertise " + type + " (NSD error " + error + ")");
            });
        }

        void unregister() {
            if (registeredName == null) return;
            registeredName = null;
            try {
                nsd.unregisterService(this);
            } catch (RuntimeException error) {
                Log.w("AirPlayTV", "Could not unregister " + type, error);
            }
        }

        @Override
        public void onUnregistrationFailed(NsdServiceInfo service, int error) {
            Log.w("AirPlayTV", "Could not unregister " + type + " (NSD error " + error + ")");
        }

        @Override
        public void onServiceUnregistered(NsdServiceInfo service) {}
    }
}
