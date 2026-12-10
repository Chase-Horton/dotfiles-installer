# Downloads the latest dotfiles-installer for Windows and runs it.
#   irm https://raw.githubusercontent.com/Chase-Horton/dotfiles-installer/main/install.ps1 | iex
# With flags:
#   & ([scriptblock]::Create((irm https://raw.githubusercontent.com/Chase-Horton/dotfiles-installer/main/install.ps1))) -only shell

# The script block keeps these settings out of the caller's session, since iex runs in it.
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # the progress bar makes Invoke-WebRequest much slower
    # Windows PowerShell 5.1 may not offer TLS 1.2 by default, and GitHub requires it.
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $url = 'https://github.com/Chase-Horton/dotfiles-installer/releases/latest/download/bootstrapper.exe'
    $exe = Join-Path $env:TEMP 'dotfiles-installer.exe'

    Write-Host 'Downloading dotfiles-installer...'
    Invoke-WebRequest -Uri $url -OutFile $exe -UseBasicParsing
    & $exe @args
} @args
