from dcompute import Sandbox

# --- 1. Create a basic sandbox ---
sandbox = Sandbox.create()
print(f"Sandbox created: {sandbox.id}")
print(f"Status: {sandbox.status}")
print(f"Expires at: {sandbox.expires_at}")

# --- 2. Run some commands ---
result = sandbox.exec("echo 'Hello from DCompute!'")
print(f"\nstdout: {result.stdout.strip()}")

result = sandbox.exec("uname -a")
print(f"System: {result.stdout.strip()}")

# --- 3. Write and run a Python script inside the sandbox ---
sandbox.exec("cat > hello.py << 'SCRIPT'\nimport sys\nprint(f'Python {sys.version}')\nfor i in range(5):\n    print(f'  iteration {i}')\nSCRIPT")

result = sandbox.exec("python3 hello.py")
print(f"\nPython script output:\n{result.stdout}")

# --- 4. Extend the timeout by 2 hours ---
new_expiry = sandbox.extend_timeout(2 * 60 * 60 * 1000)
print(f"Timeout extended, new expiry: {new_expiry}")

# --- 5. Clean up ---
sandbox.destroy()
print(f"\nSandbox {sandbox.id} destroyed.")

