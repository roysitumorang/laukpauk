<aside class="offcanvas-lg offcanvas-start app-sidebar" id="sidebar" tabindex="-1" aria-labelledby="sidebarLabel">
	<div class="offcanvas-header border-bottom">
		<h2 class="offcanvas-title h6 mb-0" id="sidebarLabel">Menu</h2>
		<button type="button" class="btn-close" data-bs-dismiss="offcanvas" data-bs-target="#sidebar" aria-label="Tutup"></button>
	</div>
	<div class="offcanvas-body p-0">
		<nav class="nav flex-column py-2 w-100" id="menu">
			{% for item in menu %}
			{% if item['sub_items'] is not empty %}
			<button class="nav-link sidebar-link{% if item['expanded'] is empty %} collapsed{% endif %}" type="button" data-bs-toggle="collapse" data-bs-target="#menu-{{ loop.index }}" aria-expanded="{% if item['expanded'] is not empty %}true{% else %}false{% endif %}" aria-controls="menu-{{ loop.index }}">
				<i class="fa-solid fa-{{ item['icon'] }} fa-fw"></i>
				<span class="flex-grow-1 text-start">{{ item['label'] }}</span>
				<i class="fa-solid fa-chevron-down sidebar-caret"></i>
			</button>
			<div class="collapse{% if item['expanded'] is not empty %} show{% endif %}" id="menu-{{ loop.index }}">
				<nav class="nav flex-column pb-1">
					{% for subItem in item['sub_items'] %}
					<a class="nav-link sidebar-sublink" href="/admin/{{ subItem['link'] }}">{{ subItem['label'] }}</a>
					{% endfor %}
				</nav>
			</div>
			{% else %}
			<a class="nav-link sidebar-link" href="/admin/{{ item['link'] }}">
				<i class="fa-solid fa-{{ item['icon'] }} fa-fw"></i>
				<span class="flex-grow-1">{{ item['label'] }}</span>
			</a>
			{% endif %}
			{% endfor %}
		</nav>
	</div>
</aside>
