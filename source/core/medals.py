import math, os, trimesh as tr
from shapely import Polygon, Point
from shapely.affinity import translate,scale
from matplotlib.textpath import TextPath
from matplotlib.font_manager import FontProperties
os.makedirs('medals',exist_ok=True)
def hexagon(r):
 return Polygon([(r*math.cos(i*math.pi/3),r*math.sin(i*math.pi/3)) for i in range(6)])
def text(s,h,y):
 p=Polygon()
 for loop in TextPath((0,0),s,size=40,prop=FontProperties(family='DejaVu Sans',weight='bold')).to_polygons():
  p=p.symmetric_difference(Polygon(loop).buffer(0))
 a,b,c,d=p.bounds
 v=min(h/(d-b),36/(c-a))
 return translate(scale(translate(p,-(a+c)/2,-(b+d)/2),v,v,origin=(0,0)),0,y)
def extrusion(p,z,h):
 return [tr.creation.extrude_polygon(a,h,engine='earcut').apply_translation([0,0,z]) for a in getattr(p,'geoms',[p])]
base=hexagon(30).buffer(-1.3).buffer(1.3,quad_segs=6)
base=scale(base,60/(base.bounds[2]-base.bounds[0]),1,origin=(0,0))
rim=base.buffer(-1.4).difference(base.buffer(-2.8))
mark=Polygon([(-6,13),(-3,12),(-1,15),(0,14),(3,18),(6,13),(4,10),(-4,10)])
for n in (3,7,14,30,60,100,180,365):
 solid=tr.boolean.union(extrusion(base,0,4)+extrusion(rim,3.8,1)+extrusion(text(str(n),13,0),3.8,1.4)+extrusion(text("TAGE",4,-12),3.8,1)+extrusion(mark,3.8,1),engine="manifold")
 cut=tr.creation.cylinder(radius=5.15,height=2.4,sections=64).apply_translation([0,0,1.0])
 solid=tr.boolean.difference([solid,cut],engine='manifold')
 assert solid.is_volume and solid.body_count==1
 file='medals/'+str(n)+'.3mf'
 solid.units='mm'
 solid.export(file)
 check=tr.load(file,force='mesh')
 assert check.is_volume and abs(check.extents[0]-60)<0.01 and check.body_count==1
 print(n,check.extents)
