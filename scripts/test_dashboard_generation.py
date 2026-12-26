import pathlib
import subprocess
import tempfile
import unittest


SCRIPT = pathlib.Path(__file__).with_name("sync-dashboards-to-configmap.sh").resolve()


class DashboardGenerationTest(unittest.TestCase):
    def test_invalid_json_does_not_replace_configmap(self):
        for content in ('{"panel": }\n', '{"panel": NaN}\n',
                        '{"panel": Infinity}\n', '{"panel": -Infinity}\n'):
            with self.subTest(content=content), tempfile.TemporaryDirectory() as temp:
                root = pathlib.Path(temp)
                infra = root / "prombench/manifests/cluster-infra"
                dashboards = infra / "dashboards"
                dashboards.mkdir(parents=True)
                (dashboards / "broken.json").write_text(content)
                configmap = infra / "grafana_dashboard_dashboards_noparse.yaml"
                configmap.write_text("existing configmap\n")

                result = subprocess.run(["bash", str(SCRIPT)], cwd=root, capture_output=True)

                self.assertNotEqual(result.returncode, 0)
                stderr = result.stderr.decode()
                self.assertIn("prombench/manifests/cluster-infra/dashboards/broken.json", stderr)
                expected_error = "JSONDecodeError" if content == '{"panel": }\n' else "Invalid JSON constant"
                self.assertIn(expected_error, stderr)
                self.assertEqual(configmap.read_text(), "existing configmap\n")

    def test_valid_json_generates_configmap(self):
        with tempfile.TemporaryDirectory() as temp:
            root = pathlib.Path(temp)
            infra = root / "prombench/manifests/cluster-infra"
            dashboards = infra / "dashboards"
            dashboards.mkdir(parents=True)
            (dashboards / "valid.json").write_text('{"panel": 1}\n')

            result = subprocess.run(["bash", str(SCRIPT)], cwd=root, capture_output=True)

            self.assertEqual(result.returncode, 0, result.stderr.decode())
            configmap = (infra / "grafana_dashboard_dashboards_noparse.yaml").read_text()
            self.assertIn('  valid.json: |\n    {"panel": 1}\n', configmap)

    def test_empty_directory_generates_configmap(self):
        with tempfile.TemporaryDirectory() as temp:
            root = pathlib.Path(temp)
            infra = root / "prombench/manifests/cluster-infra"
            (infra / "dashboards").mkdir(parents=True)

            result = subprocess.run(["bash", str(SCRIPT)], cwd=root, capture_output=True)

            self.assertEqual(result.returncode, 0, result.stderr.decode())
            self.assertIn("data:\n", (infra / "grafana_dashboard_dashboards_noparse.yaml").read_text())

    def test_valid_long_integer_is_accepted(self):
        with tempfile.TemporaryDirectory() as temp:
            root = pathlib.Path(temp)
            dashboards = root / "prombench/manifests/cluster-infra/dashboards"
            dashboards.mkdir(parents=True)
            (dashboards / "valid.json").write_text('{"panel": ' + '1' * 4301 + '}\n')

            result = subprocess.run(["bash", str(SCRIPT)], cwd=root, capture_output=True)

            self.assertEqual(result.returncode, 0, result.stderr.decode())


if __name__ == "__main__":
    unittest.main()
