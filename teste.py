import pyvisa

RECURSO = "TCPIP::192.168.1.150::inst0::INSTR"
CANAIS = range(101, 116)   # 101 a 115

rm = pyvisa.ResourceManager()   # sem NI-VISA/Keysight IO: pyvisa.ResourceManager("@py")

with rm.open_resource(RECURSO) as inst:
    inst.timeout = 30000   # em ms
    inst.read_termination = "\n"
    inst.write_termination = "\n"

    print("Instrumento:", inst.query("*IDN?"))
    print("Slot 1:", inst.query("SYST:CTYP? 100"))

    inst.write("*CLS")
    valores = inst.query_ascii_values("MEAS:VOLT:DC? (@101:115)")

    for canal, v in zip(CANAIS, valores):
        print(f"Canal {canal}: {v:.6f} V")

    print("Erros:", inst.query("SYST:ERR?"))