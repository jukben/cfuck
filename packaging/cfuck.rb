class Cfuck < Formula
  desc "thefuck-style shell command corrector powered by Claude Haiku"
  homepage "https://github.com/jukben/cfuck"
  url "https://github.com/jukben/cfuck/archive/refs/tags/v0.1.0.tar.gz"
  # sha256 computed at release time: `shasum -a 256 <tarball>` (or `brew fetch cfuck`)
  sha256 :no_check
  license "MIT"
  head "https://github.com/jukben/cfuck.git", branch: "main"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w")
  end

  test do
    assert_match "cfuck", shell_output("#{bin}/cfuck version")
  end
end
