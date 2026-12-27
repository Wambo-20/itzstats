import unittest
from probe import summarise,request_headers

class TestProbe(unittest.TestCase):
    def test_filter(self):
        p=[{"id":7,"model":"Kobra S1","key":"private","multi_color_box":{"slots":[{"index":0,"type":"PLA","rgb":[0,0,0],"color":[255,0,0]}]}}]
        j=[{"printer_id":"7","progress":25,"key":"secret","settings":"{\"supplies_usage\":300}","slice_param":{"paint_infos":[{"filament_used":12.5,"material_type":"PLA"}]}}]
        r=summarise(p,j)
        self.assertEqual(r[0]["latest_job"]["actual_material_mm"],300)
        self.assertEqual(r[0]["latest_job"]["planned_material"][0]["filament_used"],12.5)
        self.assertEqual(r[0]["ace"][0]["slots"][0]["rgb"],[255,0,0])
        self.assertNotIn("key",str(r))
        self.assertNotIn("id",r[0])
    def test_invalid_metadata(self):
        self.assertEqual(summarise([{"id":1}],[{"printer_id":1,"settings":"invalid"}])[0]["latest_job"]["actual_material_mm"],None)
    def test_signature(self):
        h=request_headers("app","secret","token","123","nonce")
        self.assertEqual(h["XX-Token"],"token")
        self.assertEqual(len(h["Xx-Signature"]),32)
        self.assertNotIn("secret",str(h))

if __name__=="__main__": unittest.main()
