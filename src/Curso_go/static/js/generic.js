function alerta(titulo="Exito!",mensaje="Se guardo correctamente.") {
   Swal.fire(
      titulo,
      mensaje,
      "success"
    );
} 

function errorModal(title="Error",texto="Ocurrio un error!"){
    Swal.fire({
        icon: "error",
        title: title,
        text: texto,
        
    });
}

 function llenarMenu(){

if(document.getElementById("ulmenu")){

fetchGet("/llenarmenu",function(data){
var contenido="";

for(var i=0;i<data.length;i++){

  contenido+=`
  <li class="nav-item">
  <a class="nav-link active" 
  href="${data[i].Ruta}">${data[i].Mensaje}</a>
</li>
  `
}

contenido+=`
<li class="nav-item">
<a class="nav-link" href="/cerrarsesion">
  Cerrar Sesion</a>
</li>
`
document.getElementById("ulmenu").innerHTML=contenido;


})

}

}

 function confirmacion(titulo="Desea guardar los cambios?", 
    subtitulo="Por favor de click en Aceptar o Cancelar!") {
    return  Swal.fire({
                title: titulo,
                text: subtitulo,
                icon: "warning",
                showCancelButton: true,
                confirmButtonColor: "#3085d6",
                cancelButtonColor: "#d33",
                confirmButtonText: "Aceptar!"
            })
} 


function Paginar(idtabla) {
    $('#'+idtabla).DataTable()
}

function validarObligatorios(){
    var error = false;
    var contenido="<ul>";
    // te devuelve un array de controles
    var obligatorios = document.getElementsByClassName("obligatorio")
    var ncontroles = obligatorios.length;
    for (var i = 0; i < ncontroles; i++) {
        if (obligatorios[i].value == "") {
            error = true;
            if(obligatorios[i].name != ""){
                contenido+=`<ol class='alert alert-danger 
                mt-2'>Debe ingresar el ${obligatorios[i].name}</ol>`
            }else {
                contenido+=`<ol class='alert alert-danger 
                mt-2'>Debe ingresar el 
                ${obligatorios[i].id.replace("txt","").replace("cbo","")}</ol>`
            }
            
        } 
    }
     contenido +="</ul>";
    return {error, contenido}
}

function get(id){
    return document.getElementById(id).value;
}
function getI(id){
    return document.getElementById(id).innerHTML;
}

function set(idcontrol,valor){
    document.getElementById(idcontrol).value=valor;
}

function sets(arrayId, arrayValores){
    for(var i=0;i<arrayId.length;i++){
        // document.getElementById(arrayId[i]).value=arrayValores[i];
         set(arrayId[i],arrayValores[i])
    }
}

function setI(idcontrol,valor){
    document.getElementById(idcontrol).innerHTML=valor;
}

function AbrirModal(id, divTabla="tabla"){
    limpiar()
    document.getElementById("divErrores").innerHTML="";
    var propiedad = document.getElementById(divTabla).getAttribute("data-t").
        replace("Id","").toLowerCase();
    if(id == 0){
        document.getElementById("lbltitulo").innerHTML="Agregar un "+ propiedad
    }else {
         document.getElementById("lbltitulo").innerHTML="Editar un "+ propiedad  
    }
}

function obtenerCheckSeleccionados(){
    var checkboxs=document.getElementsByClassName("checkbox")
    var ncheckboxs=checkboxs.length;
    var cadena="";
    var id;
    for(var i=0;i<checkboxs.length;i++){
        if(checkboxs[i].checked==true){
            id=checkboxs[i].id.replace("chk","")
            cadena+=id;
            cadena+="*"
        }
    }
    if(cadena.length > 0){
        cadena=cadena.substring(0,cadena.length-1)
        //alert(cadena)
        return cadena
    }
}

// Array(cabeceras) para pintar la tabla de pais
// ["Id producto", "Nombre", "precio"]
function pintar(url,cabeceras,camposMostrar ,divImprimir="divTabla",
mostrarEditar=false , mostrarEliminar=false,propiedadId="",
divTabla="tabla",tienePopup=true,tienecheck=false,
IsCallback=false,Callback){
  var contenido=""
  contenido+="<table data-t='"+propiedadId+"' id='"+divTabla+"' ";
  contenido+=" class='table' >"
  fetch(url).then(
      res=>res.json()
  ).then(res=>{
     
     // alert(res)
     contenido+="<thead class='table-dark' >"
     contenido+="<tr>"
     if(tienecheck){
        contenido+="<th>"
        contenido+="</th>"
     }
      for(var i=0;i<cabeceras.length;i++){
          contenido+="<th>"+cabeceras[i]+"</th>"
      }
      if(mostrarEditar==true || mostrarEliminar==true){
        contenido+="<th>Operaciones</th>"
      }
      contenido+="</tr>"
     contenido+="</thead>"
     contenido+="<tbody>"
     //Por registro
     var fila;
     var nombrePropiedadAMostrar
     for(var i=0;i<res.length;i++){
         contenido+="<tr>";
         //Objecto 
         fila=res[i]
         if(tienecheck){
            contenido+="<td>"
            contenido+=`<input type='checkbox'
            class="checkbox" 
            id='chk${fila[propiedadId]}' />`
            contenido+="</td>"
         }
         for(var j=0;j<camposMostrar.length;j++){
          nombrePropiedadAMostrar=camposMostrar[j]
          contenido+="<td>"
          contenido+=fila[nombrePropiedadAMostrar]
          contenido+="</td>"
         }
         if(mostrarEditar==true || mostrarEliminar==true){
          contenido+="<td>"
          if(mostrarEditar==true){
            contenido+=`
            
            <a class="btn btn-primary" 
            ${
                tienePopup ?
                `
                data-bs-toggle="modal"
                data-bs-target="#staticBackdrop"
                onclick='AbrirModal(${fila[propiedadId]},"${divTabla}");
                Recuperar(${fila[propiedadId]})'
                `
                :
                `
                onclick='Recuperar(${fila[propiedadId]})'
                `
            }
           >
            <svg width="1em" height="1em" viewBox="0 0 16 16" class="bi bi-box-arrow-in-down-right" fill="currentColor" xmlns="http://www.w3.org/2000/svg">
                <path fill-rule="evenodd" d="M14.5 13a1.5 1.5 0 0 1-1.5 1.5H3A1.5 1.5 0 0 1 1.5 13V8a.5.5 0 0 1 1 0v5a.5.5 0 0 0 .5.5h10a.5.5 0 0 0 .5-.5V3a.5.5 0 0 0-.5-.5H9a.5.5 0 0 1 0-1h4A1.5 1.5 0 0 1 14.5 3v10z"/>
                <path fill-rule="evenodd" d="M4.5 10a.5.5 0 0 0 .5.5h5a.5.5 0 0 0 .5-.5V5a.5.5 0 0 0-1 0v4.5H5a.5.5 0 0 0-.5.5z"/>
                <path fill-rule="evenodd" d="M10.354 10.354a.5.5 0 0 0 0-.708l-8-8a.5.5 0 1 0-.708.708l8 8a.5.5 0 0 0 .708 0z"/>
              </svg>
            </a>
            `
          }
          if(mostrarEliminar==true){
            contenido+=`
            <a class=" btn btn-danger " 
            onclick="mostrarAlerta(${fila[propiedadId]})">
            <svg width="1em" height="1em" viewBox="0 0 16 16" class="bi bi-trash" fill="currentColor" xmlns="http://www.w3.org/2000/svg">
                <path d="M5.5 5.5A.5.5 0 0 1 6 6v6a.5.5 0 0 1-1 0V6a.5.5 0 0 1 .5-.5zm2.5 0a.5.5 0 0 1 .5.5v6a.5.5 0 0 1-1 0V6a.5.5 0 0 1 .5-.5zm3 .5a.5.5 0 0 0-1 0v6a.5.5 0 0 0 1 0V6z"/>
                <path fill-rule="evenodd" d="M14.5 3a1 1 0 0 1-1 1H13v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V4h-.5a1 1 0 0 1-1-1V2a1 1 0 0 1 1-1H6a1 1 0 0 1 1-1h2a1 1 0 0 1 1 1h3.5a1 1 0 0 1 1 1v1zM4.118 4L4 4.059V13a1 1 0 0 0 1 1h6a1 1 0 0 0 1-1V4.059L11.882 4H4.118zM2.5 3V2h11v1h-11z"/>
              </svg>
        </a>
            `

          }
          contenido+="</td>"
         }

         contenido+="</tr>"
     }
     contenido+="</tbody>"
     contenido+="</table>"
     document.getElementById(divImprimir).innerHTML=contenido;
     Paginar(divTabla)
     if(IsCallback==true){
        Callback()
     }
  }
  )
 
}

function limpiar(){
    var controles = document.getElementsByClassName("form-control")
    var ncontroles = controles.length;
    for(var i = 0; i < ncontroles; i ++){
        controles[i].value = "";
    }
   
}

function pintarCombo(url,propiedadMostrar,propiedadValue,idcombo) {
    var contenido = "";
    fetch(url).then(res => res.json())
    .then(res => {
        contenido+="<option value='' selected>--Seleccione--</option>"
        var fila;
        for (var i = 0; i < res.length; i++) {
            fila = res[i]
            contenido+="<option value='"+fila[propiedadValue]+"'>";
            contenido+= fila[propiedadMostrar]+"</option>"
            
        }

        document.getElementById(idcombo).innerHTML=contenido

    })
}

function fetchGet(url,callback) {

    fetch(url).then(res => res.json())
    .then(res => {
        callback(res)
    })
}

function fetchDelete(url,IsCallback=false,Callback) {

    fetch(url).then(res => res.text())
    .then(res => {
        if(res=="1"){
            if(IsCallback==false){
                alerta()
                listar()
            }
            else{
                Callback()
            }
        }else {
            errorModal()
        }
        
    })
}

function mostrarAlerta(id){
    confirmacion("Desea eliminar realmente el registro?",
        "De click en Aceptar o Cancelar").then(res => {
            if(res.value){
                Eliminar(id)
            }
        })
}

 function fetchPost(url, objeto,IsCallback=false,Callback) {

    console.log("Sending POST request to:", url);
    console.log("Request body (object):", objeto);
    console.log("Request body (JSON string):", 
        JSON.stringify(objeto));

   fetch(url,{
    headers:{
        "Content-type":"application/json"
    },
    method:"POST",
    body:JSON.stringify(objeto)
    }).then(res => res.text())
    .then(res => {
            if(res == "1") {
                
                if(IsCallback == false){
                    alerta()
                document.getElementById("btncerrar").click()
                    listar()
                }
                else 
                    Callback()
            }else {
                errorModal()
            }
    })
} 

    

function Guardar(){
    obj = validarObligatorios()
   if(obj.error==true){
        document.getElementById("divErrores").innerHTML=obj.contenido;
        return;
   }
   confirmacion("Desea realmente guardar los cambios?",
    "Presione Aceptar o Cancelar").then(res => {
        // Aceptar
        if(res.value){
            GuardarDatos()
        }
    })
   
}

function pintarSubPopup(data,cabeceras,propiedades,idpro,nombrepro,
    IsCallback=false,Callback){

    var contenido="<table id='tablaSubPopup' data-id='"+idpro+"' class='table'>";
    contenido+="<thead>";
    contenido+="<tr>";
    for(var i=0;i<cabeceras.length;i++){
        contenido+="<th>";
            contenido+=cabeceras[i];
        contenido+="</th>";
    }
    contenido+="<th>Operaciones</th>";
    contenido+="</tr>";
    contenido+="</thead>";

    contenido+="<tbody>";
    var nombrepropiedad;
    var objetoActual;
    for(var i=0;i<data.length;i++){
        objetoActual=data[i];
        contenido+="<tr>";
        for(var j=0;j<propiedades.length;j++){
            nombrepropiedad=propiedades[j];
            contenido+="<td>";
            contenido+=objetoActual[nombrepropiedad]
            contenido+="</td>";


        }
        contenido+="<td>"
        contenido+=` 
                    <button onclick="AsignarValores(${objetoActual[idpro]},'${objetoActual[nombrepro]}')" 
                    class="btn btn-success">       
                    <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" fill="currentColor" class="bi bi-check-circle" viewBox="0 0 16 16">
                        <path d="M8 15A7 7 0 1 1 8 1a7 7 0 0 1 0 14m0 1A8 8 0 1 0 8 0a8 8 0 0 0 0 16"/>
                        <path d="m10.97 4.97-.02.022-3.473 4.425-2.093-2.094a.75.75 0 0 0-1.06 1.06L6.97 11.03a.75.75 0 0 0 1.079-.02l3.992-4.99a.75.75 0 0 0-1.071-1.05"/>
                    </svg>  
                    </button>   
                    `
        contenido+="</td>";
        contenido+="</tr>";
    }
    contenido+="</tbody>";
    contenido+="</table>";

    document.getElementById("divTablaSubPopup").innerHTML=contenido;
    Paginar("tablaSubPopup")
    if(IsCallback==true){
        Callback()
     }
}

function RecuperarPaginaActual(idtabla,indiceActual){

  while(1==1){
    var obj=document.querySelectorAll
    ("#"+idtabla+"_paginate :not(#"+idtabla+"_previous) a")
    var link
    var indiceBucle
    //No encontro la pagina seleccionada
    var encontro=false
    for(var i=0;i<obj.length;i++){
        link= obj[i]
        indiceBucle=document.querySelector
        ("#"+idtabla+"_paginate .current").innerHTML
        if(indiceBucle==indiceActual){
            encontro=true;
            break;
        }else{
            document.getElementById(idtabla+"_next").click()
            indiceSiguientePagina=document.querySelector
            ("#"+idtabla+"_paginate .current").innerHTML
            if(indiceBucle == indiceSiguientePagina){
                encontro = true;
                break;
            }
        }

    }
    if(encontro==true) break;


    }

}

function indiceActualFuncion(idtabla){
  var objPaginaActual=document.
  querySelector("#"+idtabla+"_paginate .current")
  //Capture
  return objPaginaActual.innerHTML
}