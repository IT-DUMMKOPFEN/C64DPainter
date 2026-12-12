#! /usr/bin/env python
# -*- coding: utf-8 -*-
#
# Mufflon converter GUI
#
# (c) 2010 Martin Wendt
#
# modified in 2023 by daddlerTL (Tobias Laßmann) - added palettes "Colodore", 
# "PALette" and "custom" and changed code to make it working in my
# Python 2.6 environment (e.g. changing syntax to work with newer versions
# of several libraries)
#
# This software is provided 'as-is', without any express or implied
# warranty.  In no event will the authors be held liable for any damages
# arising from the use of this software.
#
# Permission is granted to anyone to use this software for any purpose,
# including commercial applications, and to alter it and redistribute it
# freely, subject to the following restrictions:
#
# 1. The origin of this software must not be misrepresented; you must not
#    claim that you wrote the original software. If you use this software
#    in a product, an acknowledgment in the product documentation would be
#    appreciated but is not required.
# 2. Altered source versions must be plainly marked as such, and must not be
#    misrepresented as being the original software.
# 3. This notice may not be removed or altered from any source distribution.
#
# Martin Wendt c64@enthusi.de

import Tkinter
import time
import sys
import tkFileDialog
import tkMessageBox
from PIL import Image, ImageTk
import tempfile
import os
import shutil
import time
import subprocess
#import world peace
#import enthusi
#import onslaught
#--------------------
global image
global backup
global result_mode
global source_mode
global dest_mode
global preview_mode
global converter_mode
global source_photo
global preview_photo
global result_photo
global error_photo

global m_image
global m_backup
global m_result_mode
global m_source_mode
global m_dest_mode
global m_preview_mode
global m_errormap
global m_converter_mode
global m_source_photo
global m_preview_photo
global m_result_photo
global m_error_photo
global m_flicker_photo

global tmp_path
global fontsize
global shaded
global unshaded
global activated
global inactivated
global mufflon_file
global infobox
global allhopelost
global ev
ev =0

allhopelost=0
fontsize=10
smallfontsize=8

#Usage: mufflon3 <filename> --otype <output-type> --flibug --multipass --shutup --no-truncate --block-sprite-col <0-15> --itype <input-type> --imode <rastered/blended> [-o <filename>.nuf -p [--contrast <number> --brightness <number> --pname <name>.bmp]] --src-palette <deekay/pepto/palette/colodore/custom> --dest-palette <deekay/pepto/palette/colodore/custom> --bugcol <0-15> --2ink --2paper --2sprite --anything-goes -b -d --gamma <number> --saturation <number> --track --dither --lumaramp --weight_y <number> --weight_u <number> --weight_v <number> --prep_mode rgb|yuv|hsl
global fbugcolors
fbugcolors=["Black","White","Red","Cyan","Purple","Green","Blue","Yellow","Orange","Brown",
            "Light Red","Dark Grey","Grey","Light Green","Light Blue","Light Grey"]

global native_formats
native_formats=["gun","fun","fp2","drl"]

global interlace_formats
interlace_formats=["gun","fun","fp2","drl"]

global ifli_formats
ifli_formats=["gun","fun","fp2"]

global drl_formats
drl_formats=["drl"]

global accepted_types
accepted_types = (".bmp",".gun",".fun",".fp2",".drl",".jpg",".jpeg",".png",".gif",
                    ".BMP",".GUN",".FUN",".FP2",".DRL",".JPG",".JPEG",".PNG",".GIF" )


def call(*args, **kwargs):
          print 'start'
          p=subprocess.Popen(*args, **kwargs)
          while p.poll() == None:
            #infobox.update()
            time.sleep(0.01)

          #return subprocess.Popen(*args, **kwargs).poll()

#------------------------
class notebook:

    def __init__(self, master, side=Tkinter.LEFT):

        self.active_fr = None
        self.count = 0
        self.choice = Tkinter.IntVar(0)
        if side in (Tkinter.TOP, Tkinter.BOTTOM):
            self.side = Tkinter.LEFT
        else:
            self.side = Tkinter.TOP
        
        self.rb_fr = Tkinter.Frame(master, borderwidth=2, relief=Tkinter.RIDGE)
        self.rb_fr.pack(side=side, fill=Tkinter.BOTH)
        self.screen_fr = Tkinter.Frame(master, borderwidth=2, relief=Tkinter.RIDGE)
        self.screen_fr.pack(fill=Tkinter.BOTH)
        

    def __call__(self):

        return self.screen_fr

    def add_screen(self, fr, title):
        
        b = Tkinter.Radiobutton(self.rb_fr, text=title, \
            variable=self.choice, value=self.count, \
            command=lambda: self.display(fr))
        b.pack(fill=Tkinter.BOTH, side=self.side)
        if not self.active_fr:
            fr.pack(fill=Tkinter.BOTH, expand=1)
            self.active_fr = fr

        self.count += 1
        return b
    def display(self, fr):
        
        self.active_fr.forget()
        fr.pack(fill=Tkinter.BOTH, expand=1)
        self.active_fr = fr
#------------------------------------
#nufli commands
def Preview_On():
    global preview_photo
    Do_Preview()
    LPreview.config(image=preview_photo)
    LPreview.image=preview_photo

def Preview_Off():
    global source_photo
    LPreview.config(image=source_photo)
    LPreview.image=source_photo

def Resultview_On():
    global result_photo
    RPreview.config(image=result_photo)
    RPreview.image=result_photo

def Resultview_Off():
    global error_photo
    RPreview.config(image=error_photo)
    RPreview.image=error_photo

def RBMode_changed():
    smode=source_mode.get()
    if W9.cget('state')=='disabled':
      source_mode.set(dest_mode.get())

    Do_Preview()

def Prepare_changed():
    if prepare.get()=='on':
        RB_rgb.config(state='normal')
        RB_yuv.config(state='normal')
        RB_hsl.config(state='normal')
        C_dither.config(state='normal')
        C_lumaramp.config(state='normal')
        if prep_mode.get() == 'yuv':
          L_weight_u.config(state='normal')
          S_weight_u.config(state='normal')
          V_weight_u.config(state='normal')
          L_weight_v.config(state='normal')
          S_weight_v.config(state='normal')
          V_weight_v.config(state='normal')
        else:
          L_weight_u.config(state='disabled')
          S_weight_u.config(state='disabled')
          V_weight_u.config(state='disabled')
          L_weight_v.config(state='disabled')
          S_weight_v.config(state='disabled')
          V_weight_v.config(state='disabled')
    else:
        RB_rgb.config(state='disabled')
        RB_yuv.config(state='disabled')
        RB_hsl.config(state='disabled')
        C_dither.config(state='disabled')
        C_lumaramp.config(state='disabled')
        if prep_mode.get() == 'yuv':
          L_weight_u.config(state='disabled')
          S_weight_u.config(state='disabled')
          V_weight_u.config(state='disabled')
          L_weight_v.config(state='disabled')
          S_weight_v.config(state='disabled')
          V_weight_v.config(state='disabled')
        else:
          L_weight_u.config(state='disabled')
          S_weight_u.config(state='disabled')
          V_weight_u.config(state='disabled')
          L_weight_v.config(state='disabled')
          S_weight_v.config(state='disabled')
          V_weight_v.config(state='disabled')
    Do_Preview()

def Do_Preview(*bla):
    Convert(1)

def SavePreview():
    Convert(2)

def Convert(*optional):
    global result_photo
    global error_photo
    global preview_photo
    global preview_mode
    global result_mode
    global errormap
    global tmp_path
    global mufflon_file
    global infobox
    global ev
    pcomm=[]

    if W5.get()=='':
      return

    #preset to 0
    p_only=0
    if len(optional) > 0:
      p_only=int(optional[0])
      preview_mode.set('on')

    pcomm.append(mufflon_file)
    pcomm.append('--track') #PROGRESSBAR

    source_file = W5.get()
    source_path = os.path.dirname(source_file)
    source_file_name = os.path.basename(source_file)

    #OK (puuh) now check if the input-entry is a native one
    if source_file[-3:].lower() not in native_formats:
       #print 'checking bmp in %s' % tmp_path
       source_path = tmp_path
       source_file_name=source_file_name[:-4]+'.bmp'
       source_file=os.path.join(source_path,source_file_name)

    target_file=W6.get()

    #is suffix= '.nuf'?
    if target_file[-4:]!='.nuf':
       target_file+='.nuf'

    target_path=os.path.dirname(target_file)
    target_file_name=os.path.basename(target_file)

    #update entry
    W6.delete(0, Tkinter.END)
    W6.insert(0,target_file)

    pcomm.append(unicode(source_file))

    #creat basename: '/path/image.nuf' -> 'image'
    target_base=os.path.join(tmp_path,target_file_name[0:-4])

    preview_file_name   = target_base+'_preconvert.bmp'
    nuf_file_name       = target_base+'.nuf'
    result_file_name    = target_base+'_result.bmp'
    error_file_name     = target_base+'_errormap.bmp'

    preview_file = os.path.join(tmp_path,preview_file_name)
    nuf_file     = os.path.join(tmp_path,nuf_file_name)
    result_file  = os.path.join(tmp_path,result_file_name)
    error_file    = os.path.join(tmp_path,error_file_name)

    #handle ifile format
    if source_file_name[-3:].lower() in ifli_formats:
      pcomm.extend(['--itype','ifli'])
      pcomm.extend(['--imode','%s' % inputlace.get()])

    elif source_file_name[-3:].lower() in drl_formats:
      pcomm.extend(['--itype','drl','--imode','%s' % (inputlace.get())])

    else:
      pcomm.extend(['--itype','bmp'])
      pcomm.extend(['--otype','nufli','--solid'])

    pcomm.extend(['--src-palette','%s' % (source_mode.get())])
    pcomm.extend(['--dest-palette','%s' % (dest_mode.get())])
    pcomm.extend(['--brightness','%1.2f' % (float(brightness_scale.get()/100.0))])
    pcomm.extend(['--contrast','%1.2f' % (float(contrast_scale.get()/100.0))])
    pcomm.extend(['--gamma','%1.2f' % (float(gamma_scale.get()/100.0))])
    pcomm.extend(['--saturation','%1.2f' % (float(saturation_scale.get()/100.0))])

    if prepare.get()=='on':
      pcomm.append('-p')
      if dither.get()=='on':
        pcomm.append('--dither')
      if lumaramp.get()=='on':
        pcomm.append('--lumaramp')
#      pcomm.extend(['--weight_y','%1.2f' % (float(weight_y_scale.get()))])
      if prep_mode.get() == 'yuv':
        pcomm.extend(['--weight_u','%1.2f' % (float(weight_u_scale.get()/100.0))])
        pcomm.extend(['--weight_v','%1.2f' % (float(weight_v_scale.get()/100.0))])
      pcomm.extend(['--prep_mode','%s' % (prep_mode.get())])

    if multipass.get()=='on':
      pcomm.append('--multipass')

    if flibug.get()=='on':
      pcomm.append('--flibug')

    pcomm.append('--no-truncate')

    if p_only!=0:
        pcomm.extend(['--otype','bmp','--shutup','--solid'])
        #pcomm.extend(['--otype','bmp','--solid'])
        pcomm.extend(['-o','%s' % (unicode(preview_file))])
    else:
        pcomm.extend(['-o','%s' % (unicode(nuf_file))])

        infobox=Tkinter.Toplevel()
        infomsg=Tkinter.Message(infobox,anchor='w',width=200,padx=10,pady=10, text='''Conversion in progress!
Depending on your settings,
this may take a while...''')
        infomsg.pack()
        progress_bar = Tkinter.Label(infobox, text="00 %% done...")
        progress_bar.pack(anchor='center')
        infobox.update()
#    for k in range(80):
#      s += space
#      label.after(10,label.config(text=s))
#      label.update() # needed

    
    process = subprocess.Popen(pcomm, shell=False, stdout=subprocess.PIPE)
    done_check='test'
    gotten=0
    amount=0
    if p_only==0:
       print pcomm
       while (done_check.find('itsdone')<0):
       #done_check= process.communicate()[0]
         done_check=process.stdout.readline()
         gotten=gotten+1
         if gotten > 25:
           #s += space
           amount=amount+1
           gotten=0
         progress_bar.config(text='%2i %% done' % amount)
         progress_bar.update() # needed
     #print done_check
     #print done_check
    #subprocess.call(pcomm)

    #p1 = Popen(["mufflon3"], stdout=PIPE)
    #p2 = Popen(["grep", "hda"], stdin=p1.stdout, stdout=PIPE)
    #output = p2.communicate()[0]
    #print amount

    #wait here till its done :)
    #time.sleep(0.1)
    if p_only==1:
      #print 'event... %i' %ev
      #ev=ev+1
      while (done_check.find('itsdone')<0):
          done_check=process.stdout.readline()

      preview_image=Image.open(preview_file)
      preview_photo = ImageTk.PhotoImage(preview_image)
      LPreview.config(image=preview_photo)
      LPreview.image=preview_photo
      return

    if p_only==0:
      print 'copy "%s" to "%s"' % (nuf_file,target_path)
      try:
        shutil.copy (nuf_file, target_path)
      except:
        tkMessageBox.showwarning('Ooops!','Something went wrong')
        infobox.destroy()
      infobox.destroy()

    #if SavePreview called this:
    if p_only==2:
      got_path = tkFileDialog.asksaveasfilename(title="Save Pre-Convert as", filetypes=[("bmp file",".bmp"),("All files",".*")],initialdir=target_path,initialfile=os.path.basename(preview_file))
      if not got_path:
        got_path='.'
      if got_path=='.':
        return
      save_preview_path = got_path
      print 'copy "%s" to "%s"' % (preview_file,save_preview_path)
      try:
        shutil.copy (preview_file, save_preview_path)
      except:
        tkMessageBox.showwarning('Ooops!','Something went wrong')
        infobox.destroy()

    #update images
    if p_only==0:
      error_image=Image.open(error_file)
      error_photo = ImageTk.PhotoImage(error_image)
      if result_mode.get()=='off':
        RPreview.config(image=error_photo)
        RPreview.image=error_photo

      result_image=Image.open(result_file)
      result_photo = ImageTk.PhotoImage(result_image)
      if result_mode.get()=='on':
        RPreview.config(image=result_photo)
        RPreview.image=result_photo

    if preview_mode.get()=='on':
      preview_image=Image.open(preview_file)
      preview_photo = ImageTk.PhotoImage(preview_image)
      LPreview.config(image=preview_photo)
      LPreview.image=preview_photo

def Select_Open():
    global source_photo
    global accepted_types
    got_path = tkFileDialog.askopenfilename(title="Open file", filetypes=[("Image file",accepted_types),("All files",".*")])
    if not got_path:
      got_path='.'
    if got_path=='.':
      return
    file_path=got_path
    #print got_path
    file_path=os.path.normpath(file_path)
    original_file_path=file_path
    W5.delete(0, Tkinter.END)
    W5.insert(0,file_path)


    if file_path[-3:].lower() in interlace_formats:
      LA.config(state='normal')
      L0.config(state='normal')
      preview_mode.set('on')
      W6.delete(0, Tkinter.END)
      W6.insert(0,file_path[0:-4]+'.nuf')
      #source pal is set to dest_pal and inactivated
      W9.config(state='disabled')
      RB_pepto.config(state='disabled')
      RB_deekay.config(state='disabled')
      RB_palette.config(state='disabled')
      RB_colodore.config(state='disabled')
      RB_custom.config(state='disabled')
      source_mode.set(dest_mode.get())
      Do_Preview()
      return

    else:
      LA.config(state='disabled')
      L0.config(state='disabled')
      W9.config(state='normal')
      RB_pepto.config(state='normal')
      RB_deekay.config(state='normal')
      RB_palette.config(state='normal')
      RB_colodore.config(state='normal')
      RB_custom.config(state='normal')

    if file_path[-3:].lower() not in native_formats:
      print 'using own loader'
      source_image=Image.open(file_path)
      variable=source_image.convert("RGB")
      #paranoia mode requested by Deekay
      if variable.size != (320,200):
        variable=variable.resize((320,200), Image.NEAREST)
        print '** resizing'
      base_name=os.path.basename(file_path)[0:-4]
      base_name12=base_name.replace('.','_')

      temporary_bmp_file=os.path.join(tmp_path,(base_name12+'.bmp'))
      file_path=temporary_bmp_file
      variable.save(temporary_bmp_file,"BMP")
      print '**** bmp: %s ' % temporary_bmp_file
      W5.delete(0, Tkinter.END)
      W5.insert(0,original_file_path)

    #set output if still blank
    W6.delete(0, Tkinter.END)
    W6.insert(0,original_file_path[0:-4]+'.nuf')

    source_image=Image.open(file_path)
    source_photo = ImageTk.PhotoImage(source_image)
    LPreview.config(image=source_photo)
    LPreview.image=source_photo

    if preview_mode.get()=='on':
      Do_Preview()
    return file_path

def Select_Save():
    got_path = tkFileDialog.asksaveasfilename(title="Save file", filetypes=[("nuf file",".nuf"),("All files",".*")])
    if not got_path:
      got_path='.'
    if got_path=='.':
      return
    file_path = got_path
    W6.delete(0, Tkinter.END)
    W6.insert(0,file_path)
    return file_path
#--------------------
#muifli commands
def m_Preview_On():
    global m_preview_photo
    m_Do_Preview()
    m_LPreview.config(image=m_preview_photo)
    m_LPreview.image=m_preview_photo

def m_Preview_Off():
    global m_source_photo
    m_LPreview.config(image=m_source_photo)
    m_LPreview.image=m_source_photo

def m_Resultview_On():
    global m_result_photo
    m_RPreview.config(image=m_result_photo)
    m_RPreview.image=m_result_photo

def m_Resultview_Off():
    global m_error_photo
    global m_flicker_photo
    global m_result_mode
    if m_result_mode.get()=='onf':
      m_RPreview.config(image=m_flicker_photo)
      m_RPreview.image=m_flicker_photo
    else:
      m_RPreview.config(image=m_error_photo)
      m_RPreview.image=m_error_photo

def m_RBMode_changed():
    m_smode=m_source_mode.get()
    if m_W9.cget('state')=='disabled':
      m_source_mode.set(m_dest_mode.get())
    #always do preview:
    m_Do_Preview()

def m_Prepare_changed():
    if m_prepare.get()=='on':
        m_RB_rgb.config(state='normal')
        m_RB_yuv.config(state='normal')
        m_RB_hsl.config(state='normal')
        m_C_dither.config(state='normal')
        m_C_lumaramp.config(state='normal')
        if m_prep_mode.get() == 'yuv':
          m_L_weight_u.config(state='normal')
          m_S_weight_u.config(state='normal')
          m_V_weight_u.config(state='normal')
          m_L_weight_v.config(state='normal')
          m_S_weight_v.config(state='normal')
          m_V_weight_v.config(state='normal')
        else:
          m_L_weight_u.config(state='disabled')
          m_S_weight_u.config(state='disabled')
          m_V_weight_u.config(state='disabled')
          m_L_weight_v.config(state='disabled')
          m_S_weight_v.config(state='disabled')
          m_V_weight_v.config(state='disabled')

    else:
        m_RB_rgb.config(state='disabled')
        m_RB_yuv.config(state='disabled')
        m_RB_hsl.config(state='disabled')
        m_C_dither.config(state='disabled')
        m_C_lumaramp.config(state='disabled')
        if m_prep_mode.get() == 'yuv':
          m_L_weight_u.config(state='disabled')
          m_S_weight_u.config(state='disabled')
          m_V_weight_u.config(state='disabled')
          m_L_weight_v.config(state='disabled')
          m_S_weight_v.config(state='disabled')
          m_V_weight_v.config(state='disabled')
        else:
          m_L_weight_u.config(state='disabled')
          m_S_weight_u.config(state='disabled')
          m_V_weight_u.config(state='disabled')
          m_L_weight_v.config(state='disabled')
          m_S_weight_v.config(state='disabled')
          m_V_weight_v.config(state='disabled')
    m_Do_Preview()

def m_Do_Preview(*bla):
    m_Convert(1)

def m_SavePreview():
    m_Convert(2)

def m_Convert(*m_optional):
    global m_result_photo
    global m_error_photo
    global m_flicker_photo
    global m_preview_photo
    global m_preview_mode
    global m_result_mode
    global m_errormap
    global tmp_path
    global fbugcol
    global fbugcolors
    global mufflon_file
    global infobox
    m_pcomm=[]

    if m_W5.get()=='':
      return
    #preset to 0
    m_p_only=0
    if len(m_optional) > 0:
      m_p_only=int(m_optional[0])
      m_preview_mode.set('on')

    m_pcomm.append(mufflon_file)

    source_file = m_W5.get()
    source_path = os.path.dirname(source_file)
    source_file_name = os.path.basename(source_file)

    #OK (puuh) now check if the input-entry is a native one
    if source_file[-3:].lower() not in native_formats:
       #print 'checking bmp in %s' % tmp_path
       source_path = tmp_path
       source_file_name=source_file_name[:-4]+'.bmp'
       source_file=os.path.join(source_path,source_file_name)

    target_file=m_W6.get()

    #is suffix= '.nuf'?
    if target_file[-4:]!='.mui':
       target_file+='.mui'

    target_path=os.path.dirname(target_file)
    target_file_name=os.path.basename(target_file)

    #update entry
    m_W6.delete(0, Tkinter.END)
    m_W6.insert(0,target_file)

    m_pcomm.append(unicode(source_file))

    #creat basename: '/path/image.nuf' -> 'image'
    target_base=os.path.join(tmp_path,target_file_name[0:-4])

    preview_file_name   = target_base+'_preconvert.bmp'
    mui_file_name       = target_base+'.mui'
    result_file_name    = target_base+'_result.bmp'
    error_file_name     = target_base+'_errormap.bmp'
    flicker_file_name     = target_base+'_flickermap.bmp'

    preview_file = os.path.join(tmp_path,preview_file_name)
    mui_file     = os.path.join(tmp_path,mui_file_name)
    result_file  = os.path.join(tmp_path,result_file_name)
    error_file    = os.path.join(tmp_path,error_file_name)
    flicker_file    = os.path.join(tmp_path,flicker_file_name)

    #handle ifile format
    if source_file_name[-3:].lower() in ifli_formats:
      m_pcomm.extend(['--itype','ifli'])
      m_pcomm.extend(['--imode','%s' % m_inputlace.get()])

    elif source_file_name[-3:].lower() in drl_formats:
      m_pcomm.extend(['--itype','drl','--imode','%s' % (m_inputlace.get())])

    else:
      m_pcomm.extend(['--itype','bmp'])

    #set to muifli always here
    m_pcomm.extend(['--otype','muifli'])
      #trucolor

    m_pcomm.extend(['--src-palette','%s' % (m_source_mode.get())])
    m_pcomm.extend(['--dest-palette','%s' % (m_dest_mode.get())])
    m_pcomm.extend(['--brightness','%1.2f' % (float(m_brightness_scale.get()/100.0))])
    m_pcomm.extend(['--contrast','%1.2f' % (float(m_contrast_scale.get()/100.0))])
    m_pcomm.extend(['--gamma','%1.2f' % (float(m_gamma_scale.get()/100.0))])
    m_pcomm.extend(['--saturation','%1.2f' % (float(m_saturation_scale.get()/100.0))])

    m_pcomm.append('--no-truncate')

    if m_prepare.get()=='on':
      m_pcomm.append('-p')
      if m_dither.get()=='on':
        m_pcomm.append('--dither')
      if m_lumaramp.get()=='on':
        m_pcomm.append('--lumaramp')
      if m_prep_mode.get() == 'yuv':
        m_pcomm.extend(['--weight_u','%1.2f' % (float(m_weight_u_scale.get()/100.0))])
        m_pcomm.extend(['--weight_v','%1.2f' % (float(m_weight_v_scale.get()/100.0))])
      m_pcomm.extend(['--prep_mode','%s' % (m_prep_mode.get())])

    if m_inks.get()=='on':
      m_pcomm.append('--2ink')

    if m_papers.get()=='on':
      m_pcomm.append('--2paper')

    if m_sprites.get()=='on':
      m_pcomm.append('--2sprite')

    if m_deflicker.get()=='on':
      m_pcomm.append('-d')

    if m_bruteforce.get()=='on':
      m_pcomm.append('-b')

    m_pcomm.extend(['--bugcol','%d' % (fbugcolors.index(fbugcol.get()))])

    #if preview_mode.get()=='on':
    if m_p_only!=0:
        m_pcomm.extend(['--otype','bmp', '--shutup'])
        m_pcomm.extend(['-o','%s' % (unicode(preview_file))])
    else:
        m_pcomm.extend(['-o','%s' % (unicode(mui_file))])
        infobox=Tkinter.Toplevel()
        infomsg=Tkinter.Message(infobox,anchor='w',width=200,padx=10,pady=10, text='''Conversion in progress!
Depending on your settings,
this may take a while...''')
        infomsg.pack()
        infobox.update()

    print "this will be done:"

    print m_pcomm
    subprocess.call(m_pcomm)

    if m_p_only==1:
      m_preview_image=Image.open(preview_file)
      m_preview_photo = ImageTk.PhotoImage(m_preview_image)
      m_LPreview.config(image=m_preview_photo)
      m_LPreview.image=m_preview_photo
      return
    #copy wanted images
    #if not preview: copy result.nuf
    if m_p_only==0:
      print 'copy "%s" to "%s"' % (mui_file,target_path)
      try:
        shutil.copy (mui_file, target_path)
      except:
        tkMessageBox.showwarning('Ooops!','Something went wrong')
        infobox.destroy()
      infobox.destroy()

    #if SavePreview called this:
    if m_p_only==2:
      got_path = tkFileDialog.asksaveasfilename(title="Save Pre-Convert as", filetypes=[("bmp file",".bmp"),("All files",".*")],initialdir=target_path,initialfile=os.path.basename(preview_file))
      if not got_path:
        got_path='.'
      if got_path=='.':
        return
      save_preview_path = got_path
      print 'copy "%s" to "%s"' % (preview_file,save_preview_path)
      try:
        shutil.copy (preview_file, save_preview_path)
      except:
        tkMessageBox.showwarning('Ooops!','Something went wrong')
        infobox.destroy()

    #update images
    if m_p_only==0:
      #1
      m_error_image=Image.open(error_file)
      m_error_photo = ImageTk.PhotoImage(m_error_image)

      if m_result_mode.get()=='off':
        m_RPreview.config(image=m_error_photo)
        m_RPreview.image=m_error_photo
      #1

      #2
      m_result_image=Image.open(result_file)
      m_result_photo = ImageTk.PhotoImage(m_result_image)

      if m_result_mode.get()=='on':
        m_RPreview.config(image=m_result_photo)
        m_RPreview.image=m_result_photo
      #2

      #3
      m_flicker_image=Image.open(flicker_file)
      m_flicker_photo = ImageTk.PhotoImage(m_flicker_image)

      if m_result_mode.get()=='onf':
        m_RPreview.config(image=m_flicker_photo)
        m_RPreview.image=m_flicker_photo
      #4

    if m_preview_mode.get()=='on':
      m_preview_image=Image.open(preview_file)
      m_preview_photo = ImageTk.PhotoImage(m_preview_image)
      m_LPreview.config(image=m_preview_photo)
      m_LPreview.image=m_preview_photo

def m_Select_Open():
    global m_source_photo
    global accepted_types
    global tmp_path
    got_path = tkFileDialog.askopenfilename(title="Open file", filetypes=[("Image file",accepted_types),("All files",".*")])
    if not got_path:
      got_path='.'
    if got_path=='.':
      return
    file_path = got_path
    #print file_path
    file_path=os.path.normpath(file_path)
    #print file_path
    original_file_path=file_path
    m_W5.delete(0, Tkinter.END)
    m_W5.insert(0,file_path)

    if file_path[-3:].lower() in interlace_formats:
      m_LA.config(state='normal')
      m_L0.config(state='normal')
      m_preview_mode.set('on')
      m_W6.delete(0, Tkinter.END)
      m_W6.insert(0,file_path[0:-4]+'.mui')
      m_W9.config(state='disabled')
      m_RB_pepto.config(state='disabled')
      m_RB_deekay.config(state='disabled')
      m_RB_palette.config(state='disabled')
      m_RB_colodore.config(state='disabled')
      m_RB_custom.config(state='disabled')
      m_source_mode.set(m_dest_mode.get())
      m_Do_Preview()
      return

    else:
        m_LA.config(state='disabled')
        m_L0.config(state='disabled')
        m_W9.config(state='normal')
        m_RB_pepto.config(state='normal')
        m_RB_deekay.config(state='normal')
        m_RB_palette.config(state='normal')
        m_RB_colodore.config(state='normal')
        m_RB_custom.config(state='normal')

    if file_path[-3:].lower() not in native_formats:
      print 'using own loader'
      source_image=Image.open(file_path)
      variable=source_image.convert("RGB")
      #paranoia mode
      if variable.size != (320,200):
        print variable.size
        variable=variable.resize((320,200), Image.NEAREST)
        print '** resizing'
      base_name=os.path.basename(file_path)[0:-4]
      base_name12=base_name.replace('.','_')

      temporary_bmp_file=os.path.join(tmp_path,(base_name12+'.bmp'))
      file_path=temporary_bmp_file
      variable.save(temporary_bmp_file,"BMP")
      print '**** bmp: %s ' % temporary_bmp_file
      m_W5.delete(0, Tkinter.END)
      m_W5.insert(0,original_file_path)

    #set output if still blank
    m_W6.delete(0, Tkinter.END)
    m_W6.insert(0,original_file_path[0:-4]+'.mui')

    source_image=Image.open(file_path)
    m_source_photo = ImageTk.PhotoImage(source_image)
    m_LPreview.config(image=m_source_photo)
    m_LPreview.image=m_source_photo

    if m_preview_mode.get()=='on':
      m_Do_Preview()
    return file_path

def m_Select_Save():
    got_path = tkFileDialog.asksaveasfilename(title="Save file", filetypes=[("mui file",".mui"),("All files",".*")])
    if not got_path:
      got_path='.'
    if got_path=='.':
      return
    file_path = got_path
    m_W6.delete(0, Tkinter.END)
    m_W6.insert(0,file_path)
    return file_path
#----------------------------------------------------
#new defs
def  m_StoreAll():
      #store all the generated bmp-images
      #required: result,error,flicker-file + target_path
      target_file=m_W6.get()
      target_path=os.path.dirname(target_file)
      target_file_name=os.path.basename(target_file)
      target_base=os.path.join(tmp_path,target_file_name[0:-4])
      result_file_name    = target_base+'_result.bmp'
      error_file_name     = target_base+'_errormap.bmp'
      flicker_file_name     = target_base+'_flickermap.bmp'
      result_file  = os.path.join(tmp_path,result_file_name)
      error_file    = os.path.join(tmp_path,error_file_name)
      flicker_file    = os.path.join(tmp_path,flicker_file_name)
      print 'copy "%s" to "%s"' % (result_file,target_path)
      print 'copy "%s" to "%s"' % (error_file,target_path)
      print 'copy "%s" to "%s"' % (flicker_file,target_path)
      try:
        shutil.copy (result_file, target_path)
        shutil.copy (error_file, target_path)
        shutil.copy (flicker_file, target_path)
      except:
        tkMessageBox.showwarning('Ooops!','Something went wrong')
        infobox.destroy()

def StoreAll():
      #store all the generated bmp-images
      #required: result,error,flicker-file + target_path
      target_file=W6.get()
      target_path=os.path.dirname(target_file)
      target_file_name=os.path.basename(target_file)
      target_base=os.path.join(tmp_path,target_file_name[0:-4])
      result_file_name    = target_base+'_result.bmp'
      error_file_name     = target_base+'_errormap.bmp'
      result_file  = os.path.join(tmp_path,result_file_name)
      error_file    = os.path.join(tmp_path,error_file_name)
      print 'copy "%s" to "%s"' % (result_file,target_path)
      print 'copy "%s" to "%s"' % (error_file,target_path)
      try:
        shutil.copy (result_file, target_path)
        shutil.copy (error_file, target_path)
      except:
        tkMessageBox.showwarning('Ooops!','Something went wrong')
        infobox.destroy()
#----------------------------------------------------
print 'GUI Version 1.03 / 21.09.2010'
a = Tkinter.Tk()
n = notebook(a, Tkinter.TOP)
root=Tkinter.Frame(n())
evil=Tkinter.Frame(n())
#root = Tkinter.Tk()
a.title('Mufflon 3.0 - High Quality Commodore 64 Imageconverter')
a.resizable(Tkinter.FALSE,Tkinter.FALSE)

tmp_path=tempfile.mkdtemp()

#check for mufflon binary
current_path=os.getcwd()
if os.path.exists(os.path.join(current_path,'mufflon3')):
  print 'found mufflon3 in current dir'
  mufflon_file = './mufflon3'
else:
  print 'assuming mufflon3 to be in PATH'
  mufflon_file = 'mufflon3'
  
print 'running on',sys.platform
if sys.platform in ('win32','win64'):
    mufflon_file = 'mufflon3.exe '
    print 'windows detected'
    allhopelost=1
    if os.path.exists(os.path.join(current_path,'mufflon3.exe')):
      print '%s found in current dir' % mufflon_file
    else:
      tkMessageBox.showwarning('mufflon3 not found','"%s"\nnot found in current\ndirectory!' % mufflon_file)
      sys.exit()
       
#from here on, split nufli/muifli

preview=Tkinter.StringVar()
preview.set('off')
row=0

W3=Tkinter.Label(root,text='Input File:')
W3.grid(row=row,column=0,sticky='E')

W5=Tkinter.Entry(root)
W5.grid(row=row,column=1,columnspan=6,sticky='WE')

W7=Tkinter.Button(root,text='Select...',command=Select_Open)
W7.grid(row=row,column=7,sticky='WE',padx=5)
row+=1

T1=Tkinter.Label(root,text='Input filetypes can be any PC gfx, IFLI (.gun/.fun/.fp2) or Drazlace (.drl)',font=("Helvetica",fontsize))
T1.grid(row=row,column=1,columnspan=6,sticky='W')
row+=1

W4=Tkinter.Label(root,text='Output File (.nuf):')
W4.grid(row=row,column=0,sticky='E')

W6=Tkinter.Entry(root)
W6.grid(row=row,column=1,columnspan=6,sticky='WE')

W8=Tkinter.Button(root,text='Select...',command=Select_Save)
W8.grid(row=row,column=7,sticky='WE',padx=5)
row+=1

T2=Tkinter.Label(root,text=' Note: Every image is also executable with SYS12288 / JMP $3000',font=("Helvetica",fontsize))
T2.grid(row=row,column=1,columnspan=5,sticky='W')
row+=1

W9=Tkinter.Label(root,text='Source Palette',font=("Helvetica",fontsize))
W9.grid(row=row,column=0,sticky='W')

L_dest_pal=Tkinter.Label(root,text='Destination Palette',font=("Helvetica",fontsize))
L_dest_pal.grid(row=row,column=4,sticky='W')
row+=1

F1=Tkinter.Frame(root,borderwidth=5,relief='ridge')
F1.grid(row=row,column=0,columnspan=4,sticky='WE')

F2=Tkinter.Frame(root,borderwidth=5,relief='ridge')
F2.grid(row=row,column=4,columnspan=1,sticky='NWE')

F3=Tkinter.Frame(root)
F3.grid(row=row,column=5,columnspan=3,sticky='NWE')

flibug=Tkinter.StringVar()
flibug.set('on')

multipass=Tkinter.StringVar()
multipass.set('off')

dither=Tkinter.StringVar()
dither.set('off')

lumaramp=Tkinter.StringVar()
lumaramp.set('off')

prepare=Tkinter.StringVar()
prepare.set('off')

preview_mode='off'
result_mode='on'

C_flibug=Tkinter.Checkbutton(F3, text='Render FLI-bug',variable=flibug,onvalue='on',offvalue='off')
C_flibug.grid(row=5,column=6,columnspan=2,sticky='W')

C_multipass=Tkinter.Checkbutton(F3, text='FLI-bug Multiple Passes (slow)',variable=multipass,onvalue='on',offvalue='off')
C_multipass.grid(row=6,column=6,columnspan=2,sticky='W')

row+=1

F4=Tkinter.Frame(root,borderwidth=5,relief='ridge')
F4.grid(row=row,column=0,columnspan=4,sticky='NWE')

F5=Tkinter.Frame(root,borderwidth=5,relief='ridge')
F5.grid(row=row,column=4,columnspan=4,sticky='NWE')

preview_mode = Tkinter.StringVar()
preview_mode.set('off')

result_mode = Tkinter.StringVar()
result_mode.set('on')

P1 = Tkinter.Radiobutton(F4, text='Original',variable=preview_mode, value='off',command=Preview_Off)
P1.grid(row=0,column=1,sticky='E')
P2 = Tkinter.Radiobutton(F4, text='Pre-Convert',variable=preview_mode, value='on',command=Preview_On)
P2.grid(row=0,column=2,sticky='W')

P3 = Tkinter.Radiobutton(F5, text='Result',variable=result_mode, value='on',command=Resultview_On)
P3.grid(row=0,column=1,sticky='E')
P4 = Tkinter.Radiobutton(F5, text='Errormap',variable=result_mode, value='off',command=Resultview_Off)
P4.grid(row=0,column=2,sticky='W')

source_photo=ImageTk.PhotoImage(Image.new("RGB", (320,200)))
result_photo=ImageTk.PhotoImage(Image.new("RGB", (320,200)))
preview_photo=ImageTk.PhotoImage(Image.new("RGB", (320,200)))
error_photo=ImageTk.PhotoImage(Image.new("RGB", (320,200)))

LPreview = Tkinter.Label(F4)
LPreview.config(image=source_photo)
LPreview.grid(column=0,columnspan=4,row=1)

RPreview = Tkinter.Label(F5)
RPreview.config(image=result_photo)
RPreview.grid(column=0,columnspan=4,row=1)

row+=1

L0=Tkinter.Label(root,text='Input Interlace\nprocessing:',font=("Helvetica",fontsize),state='disabled')
L0.grid(row=row,sticky='W')

inputlace = Tkinter.StringVar()
inputlace.set("rastered") # initial value

LA = Tkinter.OptionMenu(root, inputlace, "rastered", "blended",command=Do_Preview)
LA.config(width=6,state='disabled')
LA.grid(row=row,column=1,sticky='WE')

L1=Tkinter.Button(root,text='Save Pre-Convert',command=SavePreview)
L1.grid(row=row,column=2,columnspan=2,sticky='WE')

L2=Tkinter.Button(root,text='Convert',command=Convert)
L2.grid(row=row,column=7,sticky='w',padx=20)
#L2.grid(row=row,column=7,sticky='E')

C_flibug=Tkinter.Button(root, text='Store Result-& Errormap',command=StoreAll)
C_flibug.grid(row=row,column=4,columnspan=2,sticky='W')

MODES = [("Pepto", "pepto"),("DeeKay", "deekay"),("PALette", "palette"),("Colodore", "colodore"),("custom", "custom")]
source_mode = Tkinter.StringVar()
source_mode.set("palette")

text,mode = MODES[0]
RB_pepto = Tkinter.Radiobutton(F1, text=text,variable=source_mode, value=mode,command=RBMode_changed)
RB_pepto.grid(row=0,column=0,sticky='W')
text,mode = MODES[1]
RB_deekay = Tkinter.Radiobutton(F1, text=text,variable=source_mode, value=mode,command=RBMode_changed)
RB_deekay.grid(row=1,column=0,sticky='W')
text,mode = MODES[2]
RB_palette = Tkinter.Radiobutton(F1, text=text,variable=source_mode, value=mode,command=RBMode_changed)
RB_palette.grid(row=2,column=0,sticky='W')
text,mode = MODES[3]
RB_colodore = Tkinter.Radiobutton(F1, text=text,variable=source_mode, value=mode,command=RBMode_changed)
RB_colodore.grid(row=3,column=0,sticky='W')
text,mode = MODES[4]
RB_custom = Tkinter.Radiobutton(F1, text=text,variable=source_mode, value=mode,command=RBMode_changed)
RB_custom.grid(row=4,column=0,sticky='W')

PMODES = [("RGB", "rgb"),("YUV", "yuv"),("HSL","hsl")]
prep_mode = Tkinter.StringVar()
prep_mode.set("rgb")

RB_rgb = Tkinter.Radiobutton(F1, text=PMODES[0][0],variable=prep_mode, value=PMODES[0][1],state='disabled', command=Prepare_changed)
RB_rgb.grid(row=0,column=3,sticky='W')

RB_yuv = Tkinter.Radiobutton(F1, text=PMODES[1][0],variable=prep_mode, value=PMODES[1][1],state='disabled', command=Prepare_changed)
RB_yuv.grid(row=1,column=3,sticky='W')

RB_hsl = Tkinter.Radiobutton(F1, text=PMODES[2][0],variable=prep_mode, value=PMODES[2][1],state='disabled', command=Prepare_changed)
RB_hsl.grid(row=2,column=3,sticky='W')

L_contrast=Tkinter.Label(F1,text='Contrast',font=("Helvetica",smallfontsize),state='normal')
L_contrast.grid(row=0,column=4,sticky='E')
contrast_scale=Tkinter.DoubleVar()
contrast_scale.set(0)
S_contrast = Tkinter.Scale(F1, from_=-100, to=100,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='normal',variable=contrast_scale,command=Do_Preview)
S_contrast.grid(row=0,column=5,sticky='E')
V_contrast=Tkinter.Label(F1,textvariable=contrast_scale,font=("Helvetica",smallfontsize),state='normal')
V_contrast.grid(row=0,column=6,sticky='E')

#def callback(event):
 #   print "clicked at", event.x, event.y

L_brightness=Tkinter.Label(F1,text='Brightness',font=("Helvetica",smallfontsize),state='normal')

L_brightness.grid(row=1,column=4,sticky='E')
brightness_scale=Tkinter.DoubleVar()
brightness_scale.set(0)
S_brightness = Tkinter.Scale(F1, from_=-100, to=100,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='normal',variable=brightness_scale,command=Do_Preview)

S_brightness.grid(row=1,column=5,sticky='E')
#S_brightness.bind("<Enter>",lambda e: None)
#S_brightness.bind("<Leave>",lambda e: None)
#S_brightness.bind("<Motion>",lambda e: None)

V_brightness=Tkinter.Label(F1,textvariable=brightness_scale,font=("Helvetica",smallfontsize),state='normal')
V_brightness.grid(row=1,column=6,sticky='E')

L_gamma=Tkinter.Label(F1,text='Gamma',font=("Helvetica",smallfontsize),state='normal')
L_gamma.grid(row=2,column=4,sticky='E')
gamma_scale=Tkinter.DoubleVar()
gamma_scale.set(100)
S_gamma = Tkinter.Scale(F1, from_=0, to=200,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='normal',variable=gamma_scale,command=Do_Preview)
S_gamma.grid(row=2,column=5,sticky='E')
V_gamma=Tkinter.Label(F1,textvariable=gamma_scale,font=("Helvetica",smallfontsize),state='normal')
V_gamma.grid(row=2,column=6,sticky='E')

L_saturation=Tkinter.Label(F1,text='Saturation',font=("Helvetica",smallfontsize),state='normal')
L_saturation.grid(row=3,column=4,sticky='E')
saturation_scale=Tkinter.DoubleVar()
saturation_scale.set(100)
S_saturation = Tkinter.Scale(F1, from_=0, to=200,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='normal',variable=saturation_scale,command=Do_Preview)
S_saturation.grid(row=3,column=5,sticky='E')
V_saturation=Tkinter.Label(F1,textvariable=saturation_scale,font=("Helvetica",smallfontsize),state='normal')
V_saturation.grid(row=3,column=6,sticky='E')

C_prepare=Tkinter.Checkbutton(F1, text='Prepare',variable=prepare,onvalue='on',offvalue='off',command=Prepare_changed)
C_prepare.grid(row=0,column=1,columnspan=3,sticky='W')

C_dither=Tkinter.Checkbutton(F1, text='Dither',variable=dither,onvalue='on',offvalue='off',state='disabled',command=Do_Preview)
C_dither.grid(row=1,column=1,columnspan=3,sticky='W')

C_lumaramp=Tkinter.Checkbutton(F1, text='Respect luma ramp',variable=lumaramp,onvalue='on',offvalue='off',state='disabled',command=Do_Preview)
C_lumaramp.grid(row=2,column=1,columnspan=3,sticky='W')

L_weight_u=Tkinter.Label(F1,text='Weight U',font=("Helvetica",smallfontsize),state='disabled')
L_weight_u.grid(row=3,column=1,sticky='E')
weight_u_scale=Tkinter.DoubleVar()
weight_u_scale.set(25)
S_weight_u = Tkinter.Scale(F1, from_=0, to=100,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='disabled',variable=weight_u_scale,command=Do_Preview)
S_weight_u.grid(row=3,column=2,sticky='E')
V_weight_u=Tkinter.Label(F1,textvariable=weight_u_scale,font=("Helvetica",smallfontsize),state='disabled')
V_weight_u.grid(row=3,column=3,sticky='E')

L_weight_v=Tkinter.Label(F1,text='Weight V',font=("Helvetica",smallfontsize),state='disabled')
L_weight_v.grid(row=4,column=1,sticky='E')
weight_v_scale=Tkinter.DoubleVar()
weight_v_scale.set(50)
S_weight_v = Tkinter.Scale(F1, from_=0, to=100,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='disabled',variable=weight_v_scale,command=Do_Preview)
S_weight_v.grid(row=4,column=2,sticky='E')
V_weight_v=Tkinter.Label(F1,textvariable=weight_v_scale,font=("Helvetica",smallfontsize),state='disabled')
V_weight_v.grid(row=4,column=3,sticky='E')

dest_mode = Tkinter.StringVar()
dest_mode.set("palette")
i=0
for text, mode in MODES:
        C = Tkinter.Radiobutton(F2, text=text,
                        variable=dest_mode, value=mode,command=RBMode_changed)
        C.grid(row=i,column=0,sticky='W')
        i+=1

#*********************************************************************************
#here comes the muifli
m_preview=Tkinter.StringVar()
m_preview.set('off')
m_row=0

m_W3=Tkinter.Label(evil,text='Input File:')
m_W3.grid(row=m_row,column=0,sticky='E')

m_W5=Tkinter.Entry(evil)
m_W5.grid(row=m_row,column=1,columnspan=5,sticky='WE')

m_W7=Tkinter.Button(evil,text='Select...',command=m_Select_Open)
m_W7.grid(row=m_row,column=6,sticky='WE',padx=5)
m_row+=1

m_T1=Tkinter.Label(evil,text='Input filetypes can be any PC gfx, IFLI (.gun/.fun/.fp2) or Drazlace (.drl)',font=("Helvetica",fontsize))
m_T1.grid(row=m_row,column=1,columnspan=6,sticky='W')
m_row+=1

m_W4=Tkinter.Label(evil,text='Output File (.mui):')
m_W4.grid(row=m_row,column=0,sticky='E')

m_W6=Tkinter.Entry(evil)
m_W6.grid(row=m_row,column=1,columnspan=5,sticky='WE')

m_W8=Tkinter.Button(evil,text='Select...',command=m_Select_Save)
m_W8.grid(row=m_row,column=6,sticky='WE',padx=5)
m_row+=1

m_T2=Tkinter.Label(evil,text='Note: Every image is also executable with SYS12288 / JMP $3000',font=("Helvetica",fontsize))
m_T2.grid(row=m_row,column=1,columnspan=5,sticky='W')
m_row+=1

m_W9=Tkinter.Label(evil,text='Source Palette',font=("Helvetica",fontsize))
m_W9.grid(row=m_row,column=0,sticky='W')

m_L_indiv_cols=Tkinter.Label(evil,text='Frame-individual Colors',font=("Helvetica",fontsize))
m_L_indiv_cols.grid(row=m_row,column=4,sticky='W')

m_L_dest_pal=Tkinter.Label(evil,text='Destination Palette',font=("Helvetica",fontsize))
m_L_dest_pal.grid(row=m_row,column=5,sticky='W')
m_row+=1

m_F1=Tkinter.Frame(evil,borderwidth=5,relief='ridge')
m_F1.grid(row=m_row,column=0,columnspan=4,sticky='NWES')

m_F2=Tkinter.Frame(evil,borderwidth=5,relief='ridge')
m_F2.grid(row=m_row,column=4,columnspan=1,sticky='NWES')

m_F2b=Tkinter.Frame(evil)
m_F2b.grid(row=m_row,column=5,columnspan=2,sticky='NWE')

m_extra_1=Tkinter.Frame(m_F2b,borderwidth=5,relief='ridge')
m_extra_1.grid(row=0,column=0,columnspan=1,sticky='WE')

m_extra_2=Tkinter.Frame(m_F2b)
m_extra_2.grid(row=1,column=0,columnspan=1,sticky='WE')

m_F3=Tkinter.Frame(evil)
m_F3.grid(row=m_row,column=6,columnspan=2,sticky='NWE')

m_inks=Tkinter.StringVar()
m_inks.set('off')

m_papers=Tkinter.StringVar()
m_papers.set('off')

m_sprites=Tkinter.StringVar()
m_sprites.set('off')

m_MN1=Tkinter.Checkbutton(m_F2, text='Different Inks',variable=m_inks,onvalue='on',offvalue='off')
m_MN1.grid(row=1,column=0,sticky='W')

m_MN2=Tkinter.Checkbutton(m_F2, text='Different Papers',variable=m_papers,onvalue='on',offvalue='off')
m_MN2.grid(row=2,column=0,sticky='W')

m_MN3=Tkinter.Checkbutton(m_F2, text='Different Sprites',variable=m_sprites,onvalue='on',offvalue='off')
m_MN3.grid(row=3,column=0,sticky='W')

m_MN4=Tkinter.Label(m_F2,text='Note: Selecting checkboxes here\nincreases rendertime and flicker,\n but reduces bugs!',font=("Helvetica",smallfontsize))
m_MN4.grid(row=4,column=0,sticky='W')

m_bruteforce=Tkinter.StringVar()
m_bruteforce.set('on')

m_preview_mode='off'
m_result_mode='on'

m_deflicker=Tkinter.StringVar()
m_deflicker.set('on')

m_dither=Tkinter.StringVar()
m_dither.set('off')

m_lumaramp=Tkinter.StringVar()
m_lumaramp.set('off')

m_prepare=Tkinter.StringVar()
m_prepare.set('off')

m_M1=Tkinter.Label(m_extra_2,text='FLI-bug color:',font=("Helvetica",fontsize))
m_M1.grid(row=0,column=0,sticky='W')

fbugcol= Tkinter.StringVar()
fbugcol.set("Black")

m_ELA = Tkinter.OptionMenu(m_extra_2, fbugcol, *fbugcolors)
m_ELA.config(width=6)
m_ELA.grid(row=0,column=1,sticky='WE')

m_C_flibug=Tkinter.Checkbutton(m_extra_2, text='Deflicker',variable=m_deflicker,onvalue='on',offvalue='off')
m_C_flibug.grid(row=1,column=0,columnspan=2,sticky='W')

m_C_multipass=Tkinter.Checkbutton(m_extra_2, text='Brute force Spritecolor',variable=m_bruteforce,onvalue='on',offvalue='off')
m_C_multipass.grid(row=2,column=0,columnspan=2,sticky='W')

m_row+=1

m_F4=Tkinter.Frame(evil,borderwidth=5,relief='ridge')
m_F4.grid(row=m_row,column=0,columnspan=4,sticky='NWE')

m_F5=Tkinter.Frame(evil,borderwidth=5,relief='ridge')
m_F5.grid(row=m_row,column=4,columnspan=4,sticky='NW')

m_preview_mode = Tkinter.StringVar()
m_preview_mode.set('off')

m_result_mode = Tkinter.StringVar()
m_result_mode.set('on')

m_P1 = Tkinter.Radiobutton(m_F4, text='Original',variable=m_preview_mode, value='off',command=m_Preview_Off)
m_P1.grid(row=0,column=1,sticky='E')
m_P2 = Tkinter.Radiobutton(m_F4, text='Pre-Convert',variable=m_preview_mode, value='on',command=m_Preview_On)
m_P2.grid(row=0,column=2,sticky='W')

m_P3 = Tkinter.Radiobutton(m_F5, text='Result',variable=m_result_mode, value='on',command=m_Resultview_On)
m_P3.grid(row=0,column=1,sticky='e')

m_P3b = Tkinter.Radiobutton(m_F5, text='Flickermap',variable=m_result_mode, value='onf',command=m_Resultview_Off)
m_P3b.grid(row=0,column=2,sticky='')

m_P4 = Tkinter.Radiobutton(m_F5, text='Errormap',variable=m_result_mode, value='off',command=m_Resultview_Off)
m_P4.grid(row=0,column=3,sticky='W')

m_source_photo=ImageTk.PhotoImage(Image.new("RGB", (320,200)))
m_result_photo=ImageTk.PhotoImage(Image.new("RGB", (320,200)))
m_preview_photo=ImageTk.PhotoImage(Image.new("RGB", (320,200)))
m_error_photo=ImageTk.PhotoImage(Image.new("RGB", (320,200)))

m_LPreview = Tkinter.Label(m_F4)
m_LPreview.config(image=m_source_photo)
m_LPreview.grid(column=0,columnspan=4,row=1)

m_RPreview = Tkinter.Label(m_F5)
m_RPreview.config(image=m_result_photo,anchor=Tkinter.CENTER)
m_RPreview.grid(column=0,columnspan=4,row=1)

m_row+=1

m_L0=Tkinter.Label(evil,text='Input Interlace\nprocessing:',font=("Helvetica",fontsize),state='disabled')
m_L0.grid(row=m_row,sticky='W')

m_inputlace = Tkinter.StringVar()
m_inputlace.set("rastered") # initial value

m_LA = Tkinter.OptionMenu(evil, m_inputlace, "rastered", "blended",command=m_Do_Preview)
m_LA.config(width=6,state='disabled')
m_LA.grid(row=m_row,column=1,sticky='WE')

m_L1=Tkinter.Button(evil,text='Save Pre-Convert',command=m_SavePreview)
m_L1.grid(row=m_row,column=2,columnspan=2,sticky='WE')

m_L2=Tkinter.Button(evil,text='Convert',command=m_Convert)
m_L2.grid(row=m_row,column=6,sticky='e',padx=20)

m_SR=Tkinter.Button(evil,text='Store Result-/Flicker- & Errormap-BMP',command=m_StoreAll)
m_SR.grid(row=m_row,column=4,columnspan=2,sticky='W')

m_MODES = [("Pepto", "pepto"),("DeeKay", "deekay"),("PALette", "palette"),("Colodore", "colodore"),("custom", "custom")]
m_source_mode = Tkinter.StringVar()
m_source_mode.set("palette")
text,mode = m_MODES[0]
m_RB_pepto = Tkinter.Radiobutton(m_F1, text=text,variable=m_source_mode, value=mode,command=m_RBMode_changed)
m_RB_pepto.grid(row=0,column=0,sticky='W')
text,mode = m_MODES[1]
m_RB_deekay = Tkinter.Radiobutton(m_F1, text=text,variable=m_source_mode, value=mode,command=m_RBMode_changed)
m_RB_deekay.grid(row=1,column=0,sticky='W')
text,mode = m_MODES[2]
m_RB_palette = Tkinter.Radiobutton(m_F1, text=text,variable=m_source_mode, value=mode,command=m_RBMode_changed)
m_RB_palette.grid(row=2,column=0,sticky='W')
text,mode = m_MODES[3]
m_RB_colodore = Tkinter.Radiobutton(m_F1, text=text,variable=m_source_mode, value=mode,command=m_RBMode_changed)
m_RB_colodore.grid(row=3,column=0,sticky='W')
text,mode = m_MODES[4]
m_RB_custom = Tkinter.Radiobutton(m_F1, text=text,variable=m_source_mode, value=mode,command=m_RBMode_changed)
m_RB_custom.grid(row=4,column=0,sticky='W')

m_PMODES = [("RGB", "rgb"),("YUV", "yuv"),("HSL","hsl")]
m_prep_mode = Tkinter.StringVar()
m_prep_mode.set("rgb")

m_RB_rgb = Tkinter.Radiobutton(m_F1, text=m_PMODES[0][0],variable=m_prep_mode, value=m_PMODES[0][1],state='disabled', command=m_Prepare_changed)
m_RB_rgb.grid(row=0,column=3,sticky='W')

m_RB_yuv = Tkinter.Radiobutton(m_F1, text=m_PMODES[1][0],variable=m_prep_mode, value=m_PMODES[1][1],state='disabled', command=m_Prepare_changed)
m_RB_yuv.grid(row=1,column=3,sticky='W')

m_RB_hsl = Tkinter.Radiobutton(m_F1, text=m_PMODES[2][0],variable=m_prep_mode, value=m_PMODES[2][1],state='disabled', command=m_Prepare_changed)
m_RB_hsl.grid(row=2,column=3,sticky='W')

m_L_contrast=Tkinter.Label(m_F1,text='Contrast',font=("Helvetica",smallfontsize),state='normal')
m_L_contrast.grid(row=0,column=4,sticky='E')
m_contrast_scale=Tkinter.DoubleVar()
m_contrast_scale.set(0)
m_S_contrast = Tkinter.Scale(m_F1, from_=-100, to=100,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='normal',variable=m_contrast_scale,command=m_Do_Preview)
m_S_contrast.grid(row=0,column=5,sticky='E')
m_V_contrast=Tkinter.Label(m_F1,textvariable=m_contrast_scale,font=("Helvetica",smallfontsize),state='normal')
m_V_contrast.grid(row=0,column=6,sticky='E')

m_L_brightness=Tkinter.Label(m_F1,text='Brightness',font=("Helvetica",smallfontsize),state='normal')
m_L_brightness.grid(row=1,column=4,sticky='E')
m_brightness_scale=Tkinter.DoubleVar()
m_brightness_scale.set(0)
m_S_brightness = Tkinter.Scale(m_F1, from_=-100, to=100,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='normal',variable=m_brightness_scale,command=m_Do_Preview)
m_S_brightness.grid(row=1,column=5,sticky='E')
m_V_brightness=Tkinter.Label(m_F1,textvariable=m_brightness_scale,font=("Helvetica",smallfontsize),state='normal')
m_V_brightness.grid(row=1,column=6,sticky='E')

m_L_gamma=Tkinter.Label(m_F1,text='Gamma',font=("Helvetica",smallfontsize),state='normal')
m_L_gamma.grid(row=2,column=4,sticky='E')
m_gamma_scale=Tkinter.DoubleVar()
m_gamma_scale.set(100)
m_S_gamma = Tkinter.Scale(m_F1, from_=0, to=200,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='normal',variable=m_gamma_scale,command=m_Do_Preview)
m_S_gamma.grid(row=2,column=5,sticky='E')
m_V_gamma=Tkinter.Label(m_F1,textvariable=m_gamma_scale,font=("Helvetica",smallfontsize),state='normal')
m_V_gamma.grid(row=2,column=6,sticky='E')

m_L_saturation=Tkinter.Label(m_F1,text='Saturation',font=("Helvetica",smallfontsize),state='normal')
m_L_saturation.grid(row=3,column=4,sticky='E')
m_saturation_scale=Tkinter.DoubleVar()
m_saturation_scale.set(100)
m_S_saturation = Tkinter.Scale(m_F1, from_=0, to=200,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='normal',variable=m_saturation_scale,command=m_Do_Preview)
m_S_saturation.grid(row=3,column=5,sticky='E')
m_V_saturation=Tkinter.Label(m_F1,textvariable=m_saturation_scale,font=("Helvetica",smallfontsize),state='normal')
m_V_saturation.grid(row=3,column=6,sticky='E')

m_C_prepare=Tkinter.Checkbutton(m_F1, text='Prepare',variable=m_prepare,onvalue='on',offvalue='off',command=m_Prepare_changed)
m_C_prepare.grid(row=0,column=1,columnspan=3,sticky='W')

m_C_dither=Tkinter.Checkbutton(m_F1, text='Dither',variable=m_dither,onvalue='on',state='disabled',offvalue='off',command=m_Do_Preview)
m_C_dither.grid(row=1,column=1,columnspan=3,sticky='W')

m_C_lumaramp=Tkinter.Checkbutton(m_F1, text='Respect luma ramp',variable=m_lumaramp,onvalue='on',state='disabled',offvalue='off',command=m_Do_Preview)
m_C_lumaramp.grid(row=2,column=1,columnspan=3,sticky='W')

m_L_weight_u=Tkinter.Label(m_F1,text='Weight U %',font=("Helvetica",smallfontsize),state='disabled')
m_L_weight_u.grid(row=3,column=1,sticky='E')
m_weight_u_scale=Tkinter.DoubleVar()
m_weight_u_scale.set(25)
m_S_weight_u = Tkinter.Scale(m_F1, from_=0, to=100,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='disabled',variable=m_weight_u_scale,command=m_Do_Preview)
m_S_weight_u.grid(row=3,column=2,sticky='E')
m_V_weight_u=Tkinter.Label(m_F1,textvariable=m_weight_u_scale,font=("Helvetica",smallfontsize),state='disabled')
m_V_weight_u.grid(row=3,column=3,sticky='E')

m_L_weight_v=Tkinter.Label(m_F1,text='Weight V %',font=("Helvetica",smallfontsize),state='disabled')
m_L_weight_v.grid(row=4,column=1,sticky='E')
m_weight_v_scale=Tkinter.DoubleVar()
m_weight_v_scale.set(50)
m_S_weight_v = Tkinter.Scale(m_F1, from_=0, to=100,resolution=1,orient=Tkinter.HORIZONTAL,font=("Helvetica",smallfontsize),showvalue='false',state='disabled',variable=m_weight_v_scale,command=m_Do_Preview)
m_S_weight_v.grid(row=4,column=2,sticky='E')
m_V_weight_v=Tkinter.Label(m_F1,textvariable=m_weight_v_scale,font=("Helvetica",smallfontsize),state='disabled')
m_V_weight_v.grid(row=4,column=3,sticky='E')

m_dest_mode = Tkinter.StringVar()
m_dest_mode.set("palette")
i=0
for text, mode in m_MODES:
        m_C = Tkinter.Radiobutton(m_extra_1, text=text,
                        variable=m_dest_mode, value=mode,command=m_RBMode_changed)
        m_C.grid(row=int(i/2),column=i-int(i/2)*2,sticky='W')
        i+=1
#*****************************************************
def About():
  top = Tkinter.Toplevel()
  top.resizable(Tkinter.FALSE,Tkinter.FALSE)
  top.title("About Mufflon 3.0")
  canv = Tkinter.Canvas(top,width=395,height=260)
  canv.config(scrollregion=canv.bbox(Tkinter.ALL))
  pic1 = Tkinter.PhotoImage(data="""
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
""")

  canv.create_image(0,0, image = pic1, anchor='nw')
  canv.image=pic1
  canv.pack(expand = Tkinter.YES, fill = Tkinter.BOTH)
  #canvas.pack()
  button= Tkinter.Button(top, text="Close", command=top.destroy)
  button.pack(side='right')

def Help():
  whole_readme="""
  
  Readme for Mufflon v3.0

Credits:
Bitbreaker/VOZ: Mufflon CLI code
Crossbow/Crest: NUFLI and MUIFLI format definitions and c64-editors code
DeeKay/Crest: Idea, Betatesting, converter strategies, Mufflon GUI design,
Samplepictures, this Readme
Mr.SID/HVSC: MacOS X GUI code
enthusi/Onslaught: Crossplatform Python-GUI-code
A Life in Hell: Windows Standalone EXE, CLI-debugging
daddlerTL: palettes added + bug fixed (see version history)

Version History:
v1.0:
Known bugs:
-none
v3.0:
-palettes PALette, Colodore and custom added
-fixed bug (broken image) that occured when saturation was set to >1 and gamma 
 was changed at the same time

Table of contents:

0.Compiling

1. How to make/prepare your pictures in c64 colors
 1.1 NUFLI
  1.1.1 Preparing IFLI/Drazlace
  1.1.2 FLIbug
  1.1.3 Rasterbars
 1.2 MUIFLI

2. Using the Converter
 2.1 General Stuff
 2.2 Converter GUI options
  2.2.1 NUIFLI
  2.2.2 MUIFLI
  2.2.3 Global

3. Postprocessing pictures and working in NUFLI/MUIFLI
 3.1 General stuff
 3.2 NUFLI
 3.3 MUIFLI
 3.4 Using the editors
  3.4.1 NUFLI-Editor
  3.4.2 MUIFLI-Editor


Preface
Hello and welcome to Mufflon, the High Quality Commodore 64 Imageconverter. If
you don't know what a Commodore 64 is, this is definately not for you. This
readme was written with Commodore 64 users in mind, so there will not be any
explanations as to what "Sprites", "Bitmap", "FLI" or "Rasterbars" are.

This converter was primarily designed for rendering pictures made in c64 colors.
You can feed it with normal truecolor images and select the auto-prepare-mode,
but this will look unsatisfactory in most cases. Auto-Prepare looks at the color
of the pixel and then chooses from seven c64-colorgradients (blue, red, grey,
green etc), it also generates a 4-step dithering.


0. Compiling

You may compile the CLI-sourcecode yourself if binaries for your platform are
not available. The c-source is platform agnostic and endian-safe and only
requires a POSIX-compliant CLI and gcc, although other compilers should work,
too. Simply do a "make" with an installed GCC-toolchain. The Mac GUI (which
includes the CLI-converter) is Mac-only and requires Xcode 3.2 with the MacOS X
10.4 SDK installed for compatibility.

1. How to make/prepare your pictures in c64 colors

You simply use the PC/Mac/Linux or even c64-pixelprogram of your choice
(Photoshop, Pixen, Promotion, Timanthes, Funpaint, Drazlace, Gunpaint, flick0r,
Project One etc) to make your picture, using the exact colors in the
gradient-GIFs when converting from PC-images. This is important, don't come
crying to me because your picture looks all wrong because you used a palette the
converter does not support! ;-)
Here are the Pepto, DeeKay, PALette, Colodore and custom palettes in RGB format:

DeeKay:
0: 00/00/00 black
1: ff/ff/ff white
2: 85/1f/02 red
3: 65/cd/a8 cyan
4: a7/3b/9f purple
5: 4d/ab/19 green
6: 1a/0c/92 blue
7: eb/e3/53 yellow
8: a9/4b/02 orange
9: 44/1e/00 brown
10:d2/80/74 pink
11:46/46/46 dark grey
12:8b/8b/8b med. grey
13:8e/f6/8e lt. green
14:4d/91/d1 lt. blue
15:ba/ba/ba lt. grey

Pepto:
0: 00/00/00 black
1: FF/FF/FF white
2: 68/37/2B red
3: 70/A4/B2 cyan
4: 6F/3D/86 purple
5: 58/8D/43 green
6: 35/28/79 blue
7: B8/C7/6F yellow
8: 6F/4F/25 orange
9: 43/39/00 brown
10:9A/67/59 pink
11:44/44/44 dark grey
12:6C/6C/6C med. grey
13:9A/D2/84 lt. green
14:6C/5E/B5 lt. blue
15:95/95/95 lt. grey

PALette:
0: 00/00/00 black
1: FF/FF/FF white
2: 8A/32/3D red
3: 67/BF/B3 cyan
4: 8D/36/A1 purple
5: 4B/A6/48 green
6: 32/2D/AB blue
7: CD/D2/56 yellow
8: 8E/50/1A orange
9: 52/3D/01 brown
10:BC/63/6E pink
11:4E/4E/4E dark grey
12:76/76/76 med. grey
13:8E/E9/8B lt. green
14:6B/66/E4 lt. blue
15:A3/A3/A3 lt. grey

Colodore:
0: 00/00/00 black
1: FF/FF/FF white
2: 81/33/38 red
3: 75/CE/C8 cyan
4: 8E/3C/97 purple
5: 56/AC/4D green
6: 2E/2C/9B blue
7: ED/F1/71 yellow
8: 8E/50/29 orange
9: 55/38/00 brown
10:C4/6C/71 pink
11:4A/4A/4A dark grey
12:7B/7B/7B med. grey
13:A9/FF/9F lt. green
14:70/6D/EB lt. blue
15:B2/B2/B2 lt. grey

custom:
0: 00/00/00 black
1: FF/FF/FF white
2: B5/21/21 red
3: 73/FF/FF cyan
4: B5/21/B5 purple
5: 21/B5/21 green
6: 21/21/B5 blue
7: FF/FF/21 yellow
8: B5/73/21 orange
9: 94/42/21 brown
10:FF/73/73 pink
11:73/73/73 dark grey
12:94/94/94 med. grey
13:73/FF/73 lt. green
14:73/73/FF lt. blue
15:B5/B5/B5 lt. grey

I can't be assed to write down all the 79 interlaced colors now, just sample
them from the interlace gradient GIF or calculate them yourself by averaging the
two colors by hand! ;-)


1.1 NUFLI

1.1.1 Preparing IFLI/Drazlace

If you want to convert your Drazlace/IFLI images for NUFLI as BMP, make sure
they are in rastered form (16 colors only, square pixels like you see in the
zoom mode!), not blended. You can generate a rastered BMP either with tools such
as Comievju (Win) or View64 (Win/Linux) or you just make it yourself in your
gfx-program of choice (f.ex. if you don't have the original .drl or .fun file
anymore!): Make screengrabs of both pictures in the emulator, layer them on top
of another (with the same offset) and then generate a mask on the top half-image
layer. That mask needs to be filled with vertical 1-pixel-wide black and white
bars. Voila, rastered IFLI/Drazlace! There's a 50:50 chance you get the black
and white bars wrong, if it looks wrong, simply invert the mask. I made myself a
Photoshop-Action to ease the process, but it requires a 2x1 black/white
stripe-pattern i have predefined and I have no idea how to extract that from
Photoshop. The converter also supports direct import  of IFLIs in Gunpaint or
Funpaint 2 Format or Drazlace, and if you want to work on the picture before
conversion you can use the Save Pre-Convert button. See "Using the converter"
(2.) for more information.

Remove any of the tricks used to make IFLI/Drazlace less flickery, such as using
inbetween colors along hard vertical edges (e.g. black -> grey -> white), since
that is not necessary in static NUFLI and only adds unneccesary extra colors
horizontally, which you should always avoid. Remember: there is only a maximum
of 3 colors per char in NUFLI (Drazlace has four, max. in IFLI would be six, but
luckily that many colors are hardly ever neccesary!), with one color (sprites)
being fixed for 6 chars! So don't go overboard with the colors horizontally,
especially in NUFLI. Vertically, many colors aren't much of a problem, since
there is FLI every second line. Also make sure to align your picture to the
original cursor boundaries horizontally (vertically it does not matter thanks to
FLI!), since just a single pixel offset will generate a shitload of bugs in
colorful pictures, especially in Drazlace! Finally: Check that 320th
pixelcolumn. Depending on the editor the picture was made  in, it is often
black, and especially in the 40th colum there are no sprites, so just copy that
319th colum over and fix it a bit!

1.1.2 Preparing your own pictures

How you prepare your pictures is up to you, I've described how I do it for
MUIFLI in Photoshop in section 1.2, the only difference in static NUFLI would be
to use 8-color gradients instead of 15-color ones.

1.1.2 FLIbug

Remember NUFLI offers GFX in the FLIbug, so why not use this chance to extend
your IFLI-picture into those first three characters? ;-) In most cases, the
FLIbug is even more colorful than the rest of the picture, since there are 5
colors (4 plus light grey, 6 in the AFLI-lines) the converter can use (instead
of 3), and even two of them are hires pixels (instead of one in the picture
itself!).

1.1.3 Rasterbars

It didn't take me long to convince Crossbow of this feature, so since we now
cover the whole width of the screen, there is even the possibility of rasterbars
for the border in NUFLI! Check out Duce's Iskender and Peacemaker, the
end-NUIFLI-Logos in Crest Slide Story or Carrion's NUFLI pic in "Carrion's
Oldskool Pixels 100%" to see this in use. However, there are a few things that
need to be taken into consideration if you want to use this feature:

1) The converter does not render this. You need to set $d020 switches by hand in
the NUFLI editor.

2) color gets changed INSIDE the screen, so the left and right are offset one
pixel! Simply use something in the middle that covers the rasterbars to hide the
offset!

3) you can only change color every 2 lines.

4) you can only change color in odd lines (starting on the right side, remember,
so on the left side it shows first in even lines!), starting from line 3 (in
line 1 the register switches are taken for the initial FLIbug colors!), 5, 7, 9
up to line 199.

Section 3.4.1 has info on how to do $d020 Rasterbars in the editor.


1.2 MUIFLI

You can use whatever you like, I describe how I do it in Photoshop, but even if
you use something else you should read this since many of the basic principles
are program-independant. First, you need to keep in mind two things when
downscaling and cropping some picture into 296x200 (320x200 if you want to use
the limited MUIFLI FLIbug gfx!):
1) C64 hires pixels are NOT square! To verify this, simply draw a 25x25 square
with inverted spaces on your c64 and measure yourself! The pixel aspect ratio is
about 1:1.2 - ofcourse this also depends a lot on how the V/Hsize dials on the
back of your monitor are set. But 1:1.2 should look okay on the average setup.
So make sure to scale your picture not linear, but to squeeze it a bit
vertically!
2) Avoid sharpening the picture or using unsharp masks! Believe me: you do not
want this! Remember that bicubic interpolation automatically does sharpening, so
use bilinear interpolation instead!

Make sure you use the full brightness spectrum all the way from black to white
well (auto-levels/auto-contrast). With most pictures, it helps to do a little
level adjust before further processing, to get some more contrast without losing
any details in the white/black areas, like you would if you simply used the
contrast slider. To achieve this, it is a good idea to use a level adjust curve
that looks like a stretched-out s, this amplifies the bright and dark areas a
bit and makes sure your picture does not look like a bland grey mess with some
bright and dark spots on the real machine.
Remember that the c64 luminance gradient is not linear!

I prepared the MUIFLI example pictures by converting into 15 greys (In
Photoshop, do a convert to Greyscale and then back to RGB before converting to
indexed colors, simply desaturating the picture does NOT do greyscale with the
proper RGB weighting!) with either pattern or floyd steinberg dithering (floyd
works better in most cases, in Hires it looks quite okay on c64!) and then
assigning a fitting gradient by sampling colors from the interlace gradient GIF.
I always use 8-color-gradients, using only one color per gradient from the
green/pink/med. grey/lt. blue cluster, since gradients look smoother that way. 8
solid colors plus 7 inbetween colors = 15 luminance levels. You may opt for
non-linear gradients, wildly choosing from the palette whatever suits you, but
you need to remember that gradients that go mix-color -> solid color -> mix
color -> solid color generate WAY less bugs than gradients where mixed colors
follow one another. If you do a gradient that uses primarily  mixed colors, you
most definately must enable the frame-individual colorswitches when converting -
which means you will get more flicker.
When I have the picture in a single 15-color c64-gradient, I simply copy it over
to a new picture and add a transparency mask to it. This process is repeated for
however many color gradients I want for the picture. Then I just draw in the
transparency masks with the pencil tool (this is important, the mask needs to be
black/white only, no greyscale antialiasing such as with the brush tool, which
would add inbetween colors the converter does not understand!).
The bottom layer should be the most prominent gradient and does not need a mask,
that way you make sure every pixel is set in the resulting picture - It may not
be colored properly, but it's set! ;-)
I've enclosed a PSD so you can check out what this looks like!
Sometimes, depending on the picture, it helps to convert it into more grey
levels than you need in the end, and then assigning several levels the same c64
target color. For example if some picture needs more shades in darker or lighter
areas this usually helps.

Always remember: This is not $d016 interlace. It is totally up to you where and
how you use interlace (in the form of interlaced colors!). If you just want
smooth fades for your blurry background, you can have that, while the foreground
is static in 16 colors!

FLIbug gfx: As mentioned, there are three colors possible in the 24x200 area on
the left, the first three characters: Grey, a Spritecolor of your choice and an
interlaced mix-color of these two. You will not be able to work on this manually
in the editor later on, so make sure everything is fine there before you convert
your picture! Don't worry,  there won't be any conversion bugs in that area if
you just stick to these three possible colors.


2. Using the Converter


2.1 General stuff

Input file restrictions:
Thanks to Python's Imaging Libary, a lot of PC gfx can be loaded (BMP, PNG, GIF,
JPG), if they are not 320x200 pixels, they will be re-scaled (using
nearest-neighbor scaling) into this size, no matter what the aspect ratio is.

IFLI: Funpaint 2 (packed and unpacked) or Gunpaint file format, .fun/.fp2/gun
file extension
Drazlace: Drazlace file format, .drl file extension, 320x200
resolution-interlace only, no 160x200 color interlace! The $d021 byte is read
and interpreted, however $d021 rasterbars, such as Funpaint 2 offers them, are
not supported (since they've never been used to my knowledge)!

PC-Pictures in c64 colors must be 320x200 and use either the Pepto, Deekay,
PALette, colodore or custom color palette for optimal results. For mixed colors, 
you may only use the 79 colors in the Palette-GIFs, the converter replaces any 
other unknown color with one of these.

A word about the generated files: Every unpacked file (MUF, MUI, NUF - even NUI
for NUIFLI when that editor is released!) has its displayer and speedcode
generator built in, so you can always start them directly with SYS 12288 (JMP
$3000) If you want to load it into our editors on c64, make sure there are
exactly 12 characters before the .nuf/.mui file extension!

2.2 Converter GUI options

2.2.1 NUFLI (radiobutton): Use this if you don't want interlace, best choice for
converting old 16-colored IFLIs and Drazlace pictures! Full 320x200, FLI-bug has
colorful gfx, and there's the option of $d020 rasterbars!

Input File (text field): Restrictions see above. Use the "Select"-Button or type
in your Path and filename.

Output File (text field): This is generated automatically upon opening an input
file and already has the right file extension, but can be changed by hand or
through the "Select" button if desired. Respect the 12-character limit mentioned
above if you want to load the generated .nuf into our editors!

Source Palette (radio button): This is the palette your source image is in. Use
one of the following palettes: Pepto: Best palette choice. Measured on the real
thing with a Vectorscope: Deekay: Looked great when I made it back in '97.
Somehow looks way oversaturated now: other palettes: PALette, Colodore, custom; 
Prepare truecolor: Renders truecolor-picture in dithered c64-colorgradients, 
looks at the color of the pixel and then chooses from seven c64-colorgradients
(blue, red, grey, green etc) and then does  a conversion with 16 static colors
and 4-step dithering. Do not use this if your picture is in c64-colors!
Luminance Min (slider): Adjust contrast for prepared pic. Higher values = more
black
Luminance Max (slider): Adjust contrast for prepared pic. Higher values = less
white

Destination Palette (radio button): This determines the colors the converter
works with internally and also the colors of all generated BMPs (including the
one in Pre-Convert). Use one of the following palettes: Pepto, Deekay, PALette,
Colodore, custom.
Color-replacement works different with different palettes, so in some pictures
using my (DeeKay's) palette as Destination palette does deliver better results.

Render FLI-bug (checkbox): Renders the first 3 characters (FLI-bug) as well. May
be omitted if nothing is there, but then you'll need to clear the FLIbug
manually in the editor (don't worry, there's a command for it! ;-).

FLI-bug Multiple Passes (checkbox): Enables bruteforcing of all permutations for
spritecolor combinations in the FLIbug. Was 11x slower in our tests, but only
gave a 0.5% better result. Only recommended for that final convert of your
compopicture! ;-)

Store Result- & Errormap-BMPs (button): A click on this saves the conversion
result and errormap BMPs (displayed in the bottom right image well) into the
selected target folder, with the target name as base-filename. This is useful
for checking and comparing to the original to see where it still needs manual
fixing.

Original (radiobutton, image well): Your original picture. Stays empty if IFLIs
or Drazlace pictures are loaded (check it in the Pre-Convert view!)

Pre-Convert (radiobutton, image well): The picture just before conversion.
Truecolor Prepare (if selected) and destination palette are already applied
here.

Result (radiobutton, image well): This is what the c64 conversion looks like. 

Errormap (radiobutton, image well): This shows you the erroneous areas in your
picture. The whiter the pixel, the bigger the conversion error (difference to
the original) is. Should be as black as possible for optimal results!


2.2.2 MUIFLI (radiobutton): If you want details and ultra-smooth fades through
interlace, choose this. Supports 79 colors in total. Limited FLI-bug gfx only
(lt. grey and one more color, plus the mix color of these two, no matter how
much it flickers), which are NOT editable in the editor.

Input File (text field): Restrictions see above. Use the "Select"-Button or type
in your Path and filename.

Output File (text field): This is generated automatically upon opening an input
file and already has the right file extension, but can be changed by hand or
through the "Select" button if desired. Respect the 12-character limit mentioned
above if you want to load the generated .mui into our editors!

Source Palette (radio button): This is the palette your source image is in. Use
one of the following palettes: Pepto: Best palette choice. Measured on the real
thing with a Vectorscope: Deekay: Looked great when I made it back in '97.
Somehow looks way oversaturated now: other palettes: PALette, colodore, custom; 
Prepare truecolor: Renders truecolor-picture in dithered c64-colorgradients, 
looks at the color of the pixel and then chooses from seven c64-colorgradients 
(blue, red, grey, green etc) and then does  a conversion with 79 interlaced
colors and 4-step dithering. Do not use this if your picture is in c64-colors!
Luminance Min (slider): Adjust contrast for prepared pic. Higher values = more
black
Luminance Max (slider): Adjust contrast for prepared pic. Higher values = less
white

Store Result-/Flicker-/Errormap-BMPs (button): A clickon this saves the
conversion result, flickermap and errormap BMPs (displayed in the bottom right
image well) into the selected target folder, with the target name as
base-filename. This is useful for checking and comparing to the original to see
where it still needs manual fixing.

Frame-individual colors: This determines what colors should be different in both
frames. The more checkboxes are selected, the longer rendering takes and the
more it flickers - but on the other hand conversion bugs are reduced. Also makes
it increasingly harder to do manual work on the picture afterwards, if you have
six different colors over both frames, it is quite hard to set the pixels right!

Different inks (Checkbox): Allows different ink-colors in both frames. Ink =
most important color. First choice to reduce bugs without causing too much
flicker. recommended if picture has many bugs!

Different Papers (Checkbox): Allows different paper-colors in both frames. If
bugs are still bad, check this as well. Adds even more flicker.

Different Sprites (Checkbox): Allows different sprite-colors in both frames.
Last resort. Rather heavy flickering, since deflickering hardly ever works
anymore.

Destination Palette (radio button): This determines the colors the converter
works with internally and also the colors of all generated BMPs (including the
one in Pre-Convert). Use one of the following palettes: Pepto, Deekay, PALette,
Colodore, custom.
Color-replacement works different with different palettes, so in some pictures
using my (DeeKay's) palette as Destination palette does deliver better results.

FLI-bug color (pulldown): color of sprites covering the fli bug. The FLIbug in
MUIFLI only has 3 colors: This color, light grey and an interlace-mixed color of
both.

Deflicker (checkbox): Use DeeKay's deflickering method of distributing pixels
evenly across both frames. Should always be used! We are using double-wide
pixels for mixes with black, so the non-black pixels don't get "eaten" away.

Brute force spritecolor detection (checkbox): Search for the best sprite-colors
by brute force. recommended. Improves quality a bit, but makes rendering a
little slower.

Original (radiobutton, image well): Your original picture. Stays empty if IFLIs
or Drazlace pictures are loaded (check it in the Pre-Convert view!)

Pre-Convert (radiobutton, image well): The picture just before conversion.
Truecolor Prepare (if selected) and destination palette are already applied
here.

Result (radiobutton, image well): This is what the c64 conversion looks like. 

Flickermap (radiobutton, image well): This shows you how strong the flicker is.
The whiter the pixel, the more it flickers. Should be as black as possible for
optimal results!

Errormap (radiobutton, image well): This shows you the erroneous areas in your
picture. The whiter the pixel, the bigger the conversion error (difference to
the original) is. Should be as black as possible for optimal results!

2.2.3 Global: 

Input Interlace processing (pulldown): render IFLIs/Drazlaces either rastered
(16 solid colors, like in the zoom mode) or blended (like the actual IFLI looks
on c64, colorblending still through interlaced mix-colors, but with much less
flickering than before, since we use hires and better pixel distribution). Since
it uses interlace colors, "Blended" is not very useful for static NUFLI, only
use this with MUIFLI.
There's one thing about the "blended" mode: Like with PC-input-images using
mixed colors, the converter only supports those 79 colors (apart from the one
FLIbug mix color, which is lt. grey plus whatever FLIbug color is chosen!). So
even if theoretically an IFLI/Drazlace may have all 136 mixed colors that are
possible, the conversion result is always only in these 79 colors. In reality,
e.g. mixing black with white pretty much never happens though, since it simply
flickers too much. And even if it did, the converter would simply replace it
with regular medium gray, so you couldn't really tell a difference. When
converting to MUIFLI, colors are replaced anyway, it's just part of the
conversion process, but if you want 100% accurate PC-Bitmaps you should keep
this in mind.

Save Pre-Convert (button): This saves the picture in the "Pre-Convert" image
well as BMP. Use this together with the  source/destination palette switches for
easy palette remapping, which is very timesaving especially if your Image uses
mixed colors!  You can also use this to generate BMP-versions of your IFLIs and
Drazlace (or prepped truecolor) pictures for further editing/extending in PC
pixelprograms, or for general BMP conversion (e.g. screenshots for CSDB! ;-).
Note the 79-color-limitation mentioned above when using "blended" as Interlace
processing mode!

Convert (button): The big "Go!" button that processes and saves the conversion
results. GUI is unresponsive while it converts, which in the case of MUIFLI and
a lot of frame-individual colors can take quite some time.


3. Postprocessing pictures and working in NUFLI/MUIFLI

3.1 General stuff

Fear the dreaded "Black Bleed":
This is a problem you pretty much only encounter in Hires, so it's not an issue
in IFLI or Drazlace, since these formats are still multicolor. Black tends to
"eat" away other Hires pixels that it's rastered with. Emulators can't simulate
this effect right now (only Bero/fR's Micro64!). This looks WAY darker than in
your IFLI Drazlace, where the mixture of the colors is achieved through
interlace of solid lines. In MUIFLI, we try to account for this in the editor by
using a special interlace distribution pattern of double-wide pixels for
black-mixed colors, but it's not as good as if you do it manually. No chance to
do anything about this in static NUFLI, other than dithering black differently,
wider on one (the non-black) side than other colors. The "Black Bleed" effect
varies quite a bit over different VIC-, c64- and c128-revisions and also depends
on the monitor and how the dials are set, it's a bit like with the SID chip.
However, Crossbow's c128 and monitor are the only k nown setup that does not
show any black bleed at all, I've tested countless configurations and did not
find a single one that does not show any bleeding. If you want to check the
Black Bleed on your system, check CSDB for Crest's "emusuxX0r" test program.
In short: You should always check the areas where you dither with black on the
real machine after conversion - especially if the original is IFLI or Drazlace,
which looks perfectly fine with black dithering on the real machine, since it is
NOT real Hires!

If possible, fix your stuff on the real machine: Black bleed, dot-creep: these
are all effects you simply do not get in emulators. I've done most of the Crest
Slide Story fixing in VICE with scanlines and PAL-emulation activated, only to
find out very often it looks quite different on the real machine. Colors are
still somewhat different, and often PAL blending is less noticeable on the real
machine than in the emulator. Okay, the main reason to squeeze these editors
into the c64 memory was Crossbow's reluctance to make crossdev-tools, but why
not use this as an advantage? ;-) I also work much faster on the real machine
than on my iBook, where i constantly have to toggle joystick emulation on/off
and where pressing F-Keys is quite tedious.
With IFLI/Drazlace and Multicolor the difference isn't that big between real
hardware and an emulator. But with Hires and especially Hires Interlace it's a
completely different world.


3.2 NUFLI

Here's a few tricks to try out if you're starved of colors:
1) Replace colors of similar brightness. It's quite pointless to have e.g. cyan
and lt grey in the same block when you would desperately need some other colors
- Though for some reason that escapes me the converter still does this sometimes
when it chooses its colors!
2) Use dither insted of inbetween colors, e.g. you have dark and lt. grey, you
would need medium grey -> dither dark and lt grey!
3) Use inbetween colors instead of dithering. The reverse of 2), only useful in
cases where in this example the whole block would be filled with dithered
dark/lt grey -> use medium grey instead! If used wisely, this can enable you to
"free up" one color that you might need for something else. This trick is very
important vertically to get rid of those hard edges, since you can change color
every 2 lines! Got blue forming an ugly horizontal line with light blue? Just
use purple inbetween! You have half-FLI - use it!
4) Remove unneeded (mostly background) detail and focus on important stuff. No
one's gonna miss that crack that didn't really look like one in the first place!
;-)
5) Move stuff. Quite often, it already helps loads to just move stuff one pixel
to the left or right, to better match those cursor boundaries. No copy feature
in the NUFLI editor, sorry! <:-)
6) Avoid unneeded spritecolor changes. In some rare cases, it can be a boon to
have 2 different spritecolors in one block, but quite often in order to remove
unwanted blocks or lines, it also means you have to set one of the spritecolors
as bitmap color as well (or even both, I've had that, yes!) 
7) Use color brightness to smooth edges. Quite often it already helps to replace
a color with one that's just a wee bit darker or lighter to smooth some blocky
edge or something!
8) Check where sprites are really used and change the spritecolor if necessary.
It is always a hassle to change the spritecolor, since you have to fix every
block it's used in. However, quite often, Sprite color is only really used in
one or two bitmap-blocks, so it's fairly easy to change. The converter is quite
dumb after all, so quite often you can find a better suitable spritecolor
yourself!

Remember to make good use of that Nibbleswap(Star)-Key if the wide spritepixels
are aligned wrong!


3.3 MUIFLI

All the tricks for NUFLI also work in MUIFLI, but thanks to interlace, there's
some extra things to watch out for and more strategies to try.
The converter only supports 79 colors. We chose those 79 colors of the maximum
possible 136 colors to keep flickering to a minimum (check the GIF with the
interlaced colors! On the middle on each edge would be the most flickering
colors, the nearer it is to the "X" in the picture, the less it flickers!). This
means the converter simply never uses ANY color that is more than 2 brightness
levels apart. However, if you fix your picture manually, you can -and should-
use whatever interlaced color you like in smaller areas, such as antialiased
edges. If it's merely a single pixel, even black can be interlaced with white
without causing too much pain on the eyes.

Keep in mind that you can have different colors in both pictures. That way you
not only have smoother fades (thanks to interlace), but also denser fades than
in static NUFLI, because you can have three or even four colors in a single char
(without sprites!). An Example: Your fade goes from green to cyan to lt. green,
so you have green and cyan in one picture and cyan and lt. green in the other,
all in a single char and excluding the spritecolor. This adds a bit more
flicker, since green and lt. green are only in one frame each, so you can't do
deflickering by even distribution across both frames, but as long as you don't
do it in larger areas you should be okay. Having different colors in both frames
also helps a lot with antialiasing, which is always quite hard to achieve in
static NUFLI. Check out the NUIFLI Logo in Crest Slide Story to see what level
of antialiasing you can achieve thanks to interlace. 

Speaking of flicker: If possible, try to distribute the interlace evenly across
both frames. Worst flicker of all is a solid color each in every frame, least
flicker is alternating checkerboards (or vertical (hires) columns) in both
pictures. When checkerboard mixing a solid color with an interlaced one, try to
go for line-wise switching. This is what the "deflicker" switch tries to do, but
you should also keep it in mind when postprocessing your picture!

There's a very cheap and simple way to use unconventional colors in (M)UIFLI,
and you should rather do this by hand (rather quickly) in the editor than before
in the PC-Image: Since there is zero difference in luminance (which is what
causes flicker!) you can simply interlace the color-pairs with solid colors in
each frame, without hardly any noticeable flicker and requiring zero bugfixing. 
So you can have some sort of very dark grey instead of brown or blue, or some
dirty grey instead of pink or green. I found f.ex. that for naked skin it works
much better to use a mixture of dark grey and red instead of either color, since
dark grey is just too grey and red looks like a severe sunburn. It also works
quite well for skin to interlace med. grey with pink, since medium grey is a
little bit darker, and there is quite a big luma-difference between orange and
pink, so the interlace with medium grey alleviates that effect a bit. Also, a
mixture of lt. green and yellow works better for skin colors than the respective
solid colors, since it looks less saturated. Check out the "tittenmarie" and
"klumwater" pictures on samplepictures.d64, in which I've done just that!

Priorities: As with UIFLI before, a very neat trick to combat the double-wide
spritepixels is having different priorities in both pictures (use the Star-key
to swap!). So f.ex. you have brown as ink and pink as paper in one picture and
the other way around in the other picture. This allows you VERY often to smooth
out those wide sprite-pixels just nicely, to achieve that perfect edge etc!

Multicolor: Even though the converter does not support/generate multicolor, that
does not mean you can't when postprocessing your picture. So in some cases
hitting that return key just might solve your problems. Be aware though that
multicolor is not supported in NUIFLI, so once that editor is released and you
import your MUIFLI pictures, all parts where multicolor sprites are used WILL be
buggy!


3.4 Using the editors

Both editors have a help-page built in, however with the MUIFLI editor this page
is only displayed once in the beginning, so memorize it well (or make a
screenshot in an Emulator! ;-)

3.4.1 NUFLI-Editor

This has the same keymapping as the MUFLI editor, in which we structured it a
bit more logically than in the U(I)FLI editors before. Memorize the F-Keys,
they're essential. Most of the time, while fixing bugs, you'll be working with
F3 (toggle bitmap, no coloring), F2 (color ink only), F4 (color paper only) and
F7 (toggle Spritepixel). NUFLI also has the MUFLI editor's multiple Undo/Redo,
which is quite convenient if you changed a block by accident and don't remember
the original colors (wrong F-Key!) or if you want to try something out. Remember
to use the Star nibbleswap and be not afraid to change the sprite color if it's
not used too much (see the hints in 3.2). The whole editor is actually two
editors: The picture editor and the FLIbug editor, which is quite different. The
picture editor works exactly like the MUFLI editor, so I won't cover that in
detail and focus on the FLIbug-editor instead.
The first time you see the FLIbug editor after hitting Return you probably just
think "what the fuck?". Don't worry, that is a perfectly normal reaction! ;-)
Fear not, you'll get the hang of it eventually, I'll try to explain it a bit:

First, a few words about the structure of the GFX in the FLIbug: As you might
know, both colors are usually light grey there. But thanks to Crossbow's awesome
timing skills we managed to squeeze out 2 lines in every char that are regular
AFLI with freely selectable ink and paper colors (those are the lines with the
white vertical divider and the Fs!). Yes, it's a bit weird, but you don't HAVE
to use this, feel free to also use light grey there for consistency! ;-) When
fixing Drazlace pictures for Crest Slide Story I was quite often rather happy to
have these 2 lines of AFLI though. Just draw in them and color them like you
would in the regular editor. The help-pages forget to mention that you can also
set ink color with simply A-P instead of Commodore-A-P when you're in
bitmap-edit-mode.

Then there's the spritelayers, which are below the set pixels (that way you can
also use the Hires bitmap for colors, that means lt. grey mostly!) There's one
Multicolor sprite at the bottom (colors 1-3, Keys 1-3) and a hires sprite over
it (color 4, Key 4). All sprite colors can be changed, but here's the thing:
it's all progressive, starting on the top and going down, so every color change
means this color is active until the next colorchange for that color (if there
is any). Hence the four color-columns right of the middle, so you can see what
spritecolors are usable in that very line. 

Now what's that stuff on the right? That's the Spritecolor-Changes for both the
picture and the FLIbug. We tried to get the maximum out of the FLIbug without
sacrificing anything inside the picture. So what we do is we re-use those unused
color-switches inside the picture, the -quite usual - cases where a spritecolor
remains unchanged, to switch spritecolors in the FLIbug. Having checked out many
many pictures I can assure you that changing all six spritecolors in the same
line pretty much never happens, usually you have anything from 2 to 4 switches
at your disposal - which is more than enough! The six colums on the right
represent the six sprites in the picture, with one (the one on the left) being
offset one line due to timing issues. A "-" means you can set your own
colorchange there, which you do by navigating there with the cursorkeys,
selecting the color you want to change (0-4) and then pressing the color's key
(A-P). You will see the "-" changes to the number of the spritecolor you had
chosen when pressing the color key, you will also see the color change in the
respective color-column. An "x" in means that this color-switch is already
occupied by a colorchange inside the picture, a  "*" denotes a
spritepointer-change, which we need to do eight times in the lower half of the
picture. As a bonus, we added the option of making $d020 Rasterbars in the
border by pressing key 0, for the limitations see 1.1.3. There is no
color-column for this, only a "0" in the area on the right denotes a
$d020-colorswitch. You can clear any FLIbug-colorswitch (0-4) by pressing the
"-" key with the cursor on it, "x" and "*" cannot be deleted.
It is quite tedious to draw something by hand in that, that's why we made the
converter for you! ;-) But if you understand how it works, it is certainly
possible to fix/improve things within a reasonable time frame in it. You will
notice the FLIbug can even be more colorful than the rest of the picture,
because you can choose from five or even six (AFLI lines) colors instead of
merely three.
With key 5 you clear the Multicolor spritepixels. You will only need this in the
two AFLI lines, because in the lt. grey area there's only light grey paper below
the sprites, which you already have as (hires!) ink.
Undo is "U" here, not +/-  like in the regular editor, and there's only a single
undo step.

3.4.2 MUIFLI-Editor

There is very little difference to the NUFLI editor (even less to the MUFLI
editor). In MUIFLI, there's still that Multicolor option, although the converter
does not use that (use Return). Each half-picture is edited separately, like in
the old UIFLI editor. Sorry. We just couldn't think of a better/easier way with
all the layers etc, and memory is kinda limited, too. Switch pictures with
Ins/Del, preview the interlace in zoom mode with '+' (takes a second or so to
start since we need to copy stuff around!). Apart from that, the only difference
to NUFLI is that there is no undo and no FLIbug gfx. You can't even edit the
stuff the converter rendered there, so make sure it's fine before conversion!

Closing words

Hope you all have fun making gfx in our weird modes! Remember: The converter is
good, but only if you master the editors and learn how to get rid of all the
bugs and use NUFLI/MUIFLI to its full extent, you get that extra edge of
perfection! ;-) Especially mastering MUIFLI is quite a task, but in return you
get graphical quality that is absolutely stunning and opens up completely new
levels in c64 graphics. There's vast areas of new territory to be explored, so
leave the old flicker-hell of Drazlace and IFLI to die, it's been done to death
anyway! ;-)

DeeKay/Crest on Aug 4th, 2010 - Thumbs up!
"""
  help=Tkinter.Toplevel()
  s = Tkinter.Scrollbar(help)
  T = Tkinter.Text(help,width=80)
  T.focus_set()
  #s.pack(side=Tkinter.RIGHT, fill=Tkinter.Y)
  #T.pack(side=Tkinter.LEFT, fill=Tkinter.Y)
  s.grid(row=0,column=1,sticky='nes')
  T.grid(row=0,column=0,sticky='we')
  s.config(command=T.yview)
  T.config(yscrollcommand=s.set)
  T.insert(Tkinter.END, whole_readme)
  help_button= Tkinter.Button(help, text="Close", command=help.destroy)
  help_button.grid(row=1,column=0,sticky='e')

#*****************************************************
#menu is out of notebook
menu = Tkinter.Menu(a)
a.config(menu=menu)

filemenu = Tkinter.Menu(menu)
helpmenu = Tkinter.Menu(menu)
menu.add_cascade(label="File", menu=filemenu)
menu.add_cascade(label="Help", menu=helpmenu)

filemenu.add_command(label="Exit", command=a.quit)

helpmenu.add_command(label='About',command=About)
helpmenu.add_separator()
helpmenu.add_command(label='Help',command=Help)

#root.mainloop()
n.add_screen(root, "NUFLI (static)")
n.add_screen(evil, "MUIFLI (interlaced)")

if __name__ == "__main__":
        a.mainloop()

#now clean tmp dir
print 'removing "%s" again' % tmp_path
try:
  shutil.rmtree(tmp_path)
except:
  tkMessageBox.showwarning('Ooops!','Something went wrong')
  infobox.destroy()


